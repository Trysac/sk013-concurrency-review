#!/bin/sh
# Lite POSIX concurrency scanner covering SK013-R02, SK013-R03, SK013-R11, and SK013-R12.
set -u

if [ "$#" -eq 0 ]; then
    echo "usage: scan.sh <paths...>" >&2
    exit 2
fi

for arg in "$@"; do
    if [ ! -e "$arg" ]; then
        echo "error: path not found: $arg" >&2
        exit 2
    fi
done

found=0

scan_one_file() {
    file="$1"
    case "$file" in
        *.go)
            out=$(awk '
            {
                line = $0
                sub(/\/\/.*/, "", line)
                if (line ~ /go[ 	]+func[ 	]*\(/) {
                    in_go = 1
                    go_depth = 0
                }
                if (in_go) {
                    tmp = line
                    opens = gsub(/\{/, "{", tmp)
                    closes = gsub(/\}/, "}", tmp)
                    go_depth = go_depth + opens - closes
                    if (line ~ /[A-Za-z0-9_]+\.Add[ 	]*\(/) {
                        printf "%s:%d: SK013-R02 WaitGroup.Add called inside goroutine (heuristic)\n", FILENAME, FNR
                    }
                    if (go_depth <= 0) {
                        in_go = 0
                    }
                }
                if (line ~ /[A-Za-z0-9_.]+\.(RLock|Lock)[ 	]*\([ 	]*\)/ && line !~ /defer/) {
                    lock_line[FNR] = FNR
                }
                if (line ~ /defer[ 	]+[A-Za-z0-9_.]+\.(RUnlock|Unlock)[ 	]*\([ 	]*\)/) {
                    for (k in lock_line) {
                        if (FNR - k <= 15 && FNR >= k) {
                            delete lock_line[k]
                        }
                    }
                }
            }
            END {
                for (k in lock_line) {
                    printf "%s:%d: SK013-R03 Mutex Lock without matching defer Unlock (heuristic)\n", FILENAME, k
                }
            }
            ' "$file")
            if [ -n "$out" ]; then
                printf "%s\n" "$out" | sort -t: -k1,1 -k2,2n
                found=1
            fi
            ;;
        *.cs)
            out=$(awk '
            {
                line = $0
                sub(/\/\/.*/, "", line)
                if (line ~ /async[ 	]+void[ 	]+[A-Za-z_][A-Za-z0-9_]*[ 	]*\(/ && line !~ /EventArgs/ && line !~ /object[ 	]+sender/) {
                    printf "%s:%d: SK013-R11 async void method outside event handler (heuristic)\n", FILENAME, FNR
                }
                if (line ~ /\.(Result|Wait[ 	]*\(|GetAwaiter[ 	]*\([ 	]*\)\.GetResult[ 	]*\()/) {
                    printf "%s:%d: SK013-R12 synchronous blocking on Task via Result/Wait/GetResult (heuristic)\n", FILENAME, FNR
                }
            }
            ' "$file")
            if [ -n "$out" ]; then
                printf "%s\n" "$out" | sort -t: -k1,1 -k2,2n
                found=1
            fi
            ;;
    esac
}

for target in "$@"; do
    if [ -f "$target" ]; then
        scan_one_file "$target"
    elif [ -d "$target" ]; then
        file_list=$(find "$target" -type f \( -name "*.go" -o -name "*.cs" \) | sort)
        for item in $file_list; do
            scan_one_file "$item"
        done
    fi
done

if [ "$found" -ne 0 ]; then
    exit 1
fi
exit 0
