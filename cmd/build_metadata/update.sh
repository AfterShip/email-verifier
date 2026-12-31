#!/usr/bin/env bash

# description: for updating meta databases, including custom free domains and disposable domains.
#
# Refreshes the .txt lists only. The generated metadata_*.go files are built by
# `go run main.go` in this directory, which runs this script first -- editing a
# .txt list on its own leaves the compiled maps stale.
#
# Can be run from anywhere; paths resolve relative to the script.

set -euo pipefail
export LC_ALL=C

cd "$(dirname "${BASH_SOURCE[0]}")"

workdir=$(mktemp -d -t emailverifierXXXXXX)
trap 'rm -rf "$workdir"' EXIT

# --fail matters: without it curl exits 0 on an HTTP error and writes the error
# body to stdout, which then gets published as domain data.
fetch() {
    curl --silent --show-error --fail --location "$1"
}

# Upstream lists carry stray whitespace, blank lines, comments and mixed case,
# and HubSpot's is CRLF. One tbrianjones entry ends in U+00A0, which LC_ALL=C
# [[:space:]] does not match, so it needs a substitution of its own -- as
# literal bytes through $'...', since \xNN is not portable.
#
# The sort is required, not tidiness: comm below needs sorted inputs, and
# without them GNU comm aborts the run while BSD comm publishes a wrong list.
normalise() {
    sed $'s/\302\240/ /g' \
        | sed -e 's/^[[:space:]]*//' -e 's/[[:space:]]*$//' \
        | sed -e '/^$/d' -e '/^#/d' \
        | awk '{print tolower($0)}' \
        | sort -u
}

# Anything not shaped like a hostname means the fetch or the source went wrong.
# Report what gets dropped: shrinking in silence looks the same as a source
# that simply got smaller.
keep_valid_domains() {
    awk '
        /^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)+$/ { print; next }
        {
            invalid++
            if (invalid <= 10) printf "  discarding malformed entry: %s\n", $0 > "/dev/stderr"
        }
        END { if (invalid) printf "discarded %d malformed entries\n", invalid > "/dev/stderr" }
    '
}

# A count outside these bounds means the fetch returned something other than
# the data. The floors catch an empty response, which would otherwise publish
# "nothing is disposable" and let every disposable domain through as free. The
# free ceiling catches the failure that did happen: a source starting to merge
# disposable blocklists into itself, which doubled the list.
require_line_count() {
    local file=$1 min=$2 max=$3 label=$4
    local count
    count=$(wc -l < "$file")
    if [ "$count" -lt "$min" ]; then
        echo "$label: got $count entries, expected at least $min -- refusing to publish" >&2
        exit 1
    fi
    if [ "$max" != "-" ] && [ "$count" -gt "$max" ]; then
        echo "$label: got $count entries, expected at most $max -- refusing to publish" >&2
        exit 1
    fi
    echo "$label: $count entries"
}

# Reads disposable_sources.txt, the source map and the upstream list, and prints
# the domains that a trusted source has, or has a parent domain of. Every domain
# printed is in the upstream list: the source map still names domains upstream
# has since cleared, xmail.com among them. The domains of "doubt" sources go to
# doubted.txt, for step 3.
keep_trusted_domains() {
    awk -v notices="$workdir/source_notices.txt" -v doubts="$workdir/doubted.txt" '
        function matches(source, pattern) {
            if (pattern ~ /\*$/)
                return index(source, substr(pattern, 1, length(pattern) - 1)) == 1
            return source == pattern
        }
        function verdict(source,    i) {
            for (i = 1; i <= n; i++)
                if (matches(source, pattern[i])) { seen[i] = 1; return action[i] }
            return "unknown"
        }
        FNR == 1 { file++ }
        file == 1 {
            if ($1 == "trust" || $1 == "doubt" || $1 == "ignore") {
                action[++n] = $1
                sub(/^[a-z]+[ \t]+/, "")
                pattern[n] = $0
            } else if ($0 != "" && $0 !~ /^#/) {
                print "disposable_sources.txt: cannot read: " $0 > "/dev/stderr"
                failed = 1
                exit 1
            }
            next
        }
        file == 2 {
            at = match($0, /:[^:]*$/)
            source = substr($0, 1, at - 1)
            if (!(source in known)) known[source] = verdict(source)
            if (known[source] == "trust") trusted[tolower(substr($0, at + 1))] = 1
            else if (known[source] == "doubt") print tolower(substr($0, at + 1)) > doubts
            else if (known[source] == "unknown") unlisted[source]++
            next
        }
        { upstream[$0] = 1 }
        END {
            if (failed) exit 1
            for (domain in upstream) {
                name = domain
                while (index(name, ".")) {
                    if ((name in trusted) && (name in upstream)) { print domain; break }
                    name = substr(name, index(name, ".") + 1)
                }
            }
            for (source in unlisted)
                printf "new source, ignored: %s (%d domains)\n", source, unlisted[source] > notices
            for (i = 1; i <= n; i++)
                if (action[i] == "trust" && !(i in seen))
                    printf "trusted source not in the source map: %s\n", pattern[i] > notices
        }
    ' ./disposable_sources.txt "$1" "$2" | sort -u
}

# 1. update disposable domains meta databases.
#
#    Same URL as disposableDataURL in constants.go, where
#    EnableAutoUpdateDisposable fetches it at runtime. They have to match:
#    updateDisposableDomains deletes whatever the fetched list omits, so a
#    different source here means auto-update replaces most of the baked-in
#    list. TestUpdateScriptFetchesTheDisposableDataURL holds them together.
fetch https://raw.githubusercontent.com/disposable/disposable-email-domains/master/domains.json \
    | jq -r '.[]' | normalise | keep_valid_domains > "$workdir/upstream_disposable.txt"
require_line_count "$workdir/upstream_disposable.txt" 50000 - "upstream disposable domains"

#    Then remove disposable_allowlist.txt, domains the upstream list calls
#    disposable and which are not. Here rather than only at runtime because the
#    generated map is what a caller gets without EnableAutoUpdateDisposable,
#    and because step 3 subtracts this file, so a domain taken out here stays
#    in free.txt rather than being reported as neither. An entry upstream has
#    since dropped is dead weight, hence the check.
normalise < ./disposable_allowlist.txt > "$workdir/allowlist.txt"
stale=$(comm -23 "$workdir/allowlist.txt" "$workdir/upstream_disposable.txt")
if [ -n "$stale" ]; then
    echo "disposable_allowlist.txt lists domains the upstream list no longer has:" >&2
    echo "$stale" | sed 's/^/  /' >&2
    echo "remove them from disposable_allowlist.txt -- refusing to publish" >&2
    exit 1
fi
echo "disposable allowlist: $(wc -l < "$workdir/allowlist.txt") entries removed"

#    And keep only what a source in disposable_sources.txt vouches for. The
#    floor is high enough to stop the run if either of the two largest trusted
#    sources goes missing.
fetch https://raw.githubusercontent.com/disposable/disposable-email-domains/master/domains_source_map.txt \
    > "$workdir/source_map.txt"
: > "$workdir/source_notices.txt"
: > "$workdir/doubted.txt"
keep_trusted_domains "$workdir/source_map.txt" "$workdir/upstream_disposable.txt" \
    > "$workdir/trusted.txt"
cat "$workdir/source_notices.txt"
require_line_count "$workdir/trusted.txt" 33000 60000 "disposable domains from trusted sources"

#    Add disposable_extra.txt, domains no trusted source has whose mail
#    server or site is a disposable-mail service.
normalise < ./disposable_extra.txt | keep_valid_domains > "$workdir/extra.txt"
sort -u "$workdir/trusted.txt" "$workdir/extra.txt" \
    | comm -23 - "$workdir/allowlist.txt" > "$workdir/disposable.txt"
echo "disposable domains: $(wc -l < "$workdir/disposable.txt") entries"

# 2. update free domains meta databases, from every source in
#    free_domain_sources.txt plus the domains vendored in free_domains_extra.txt
while read -r source; do
    [ -n "$source" ] || continue
    fetch "$source" >> "$workdir/free_raw.txt"
    # Not every source ends with a newline -- the tbrianjones list does not --
    # so terminate each one, or its last domain merges with the first line of
    # the next. normalise drops the blank lines this leaves.
    echo >> "$workdir/free_raw.txt"
done < ./free_domain_sources.txt
cat ./free_domains_extra.txt >> "$workdir/free_raw.txt"

# 3. normalise, then drop anything known to be disposable. The free sources are
#    signup blocklists rather than provider directories -- HubSpot publishes
#    theirs under Marketing/Lead-Capture -- so they carry throwaway domains
#    alongside the real ones, and this subtraction is what separates them. It
#    also takes out what only a "doubt" source calls disposable: that is not
#    enough to call a domain disposable, but too much to call it free.
#    Then drop free_domains_excluded.txt, domains the sources still call free
#    and which are now one company's own mail. An entry no source lists any
#    more is dead weight, hence the check.
normalise < "$workdir/free_raw.txt" | keep_valid_domains > "$workdir/free_candidates.txt"
normalise < ./free_domains_excluded.txt > "$workdir/excluded.txt"
stale=$(comm -23 "$workdir/excluded.txt" "$workdir/free_candidates.txt")
if [ -n "$stale" ]; then
    echo "free_domains_excluded.txt lists domains no free source has:" >&2
    echo "$stale" | sed 's/^/  /' >&2
    echo "remove them from free_domains_excluded.txt -- refusing to publish" >&2
    exit 1
fi
normalise < "$workdir/doubted.txt" \
    | comm -12 - "$workdir/upstream_disposable.txt" \
    | comm -23 - "$workdir/allowlist.txt" \
    | sort -u - "$workdir/disposable.txt" > "$workdir/not_free.txt"
comm -23 "$workdir/free_candidates.txt" "$workdir/not_free.txt" \
    | comm -23 - "$workdir/excluded.txt" > "$workdir/free.txt"
echo "free exclusions: $(wc -l < "$workdir/excluded.txt") entries removed"
require_line_count "$workdir/free.txt" 3000 6000 "free domains"

# 4. publish, only now that both lists are known good. cat rather than mv so
#    the targets keep their permissions: mv carries mktemp's 0600 across,
#    leaving free.txt unreadable to others in the working tree of whoever ran
#    it. Not in the repository -- git records only the exec bit.
cat "$workdir/disposable.txt" > ./disposable.txt
cat "$workdir/free.txt" > ./free.txt

echo 'Complete Updating meta databases!'
