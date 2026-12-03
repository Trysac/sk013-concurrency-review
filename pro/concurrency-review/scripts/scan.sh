#!/bin/sh
set -eu

if [ "$#" -lt 1 ]; then
    echo "usage: scan.sh <path>..." >&2
    exit 2
fi

found=0

for file in "$@"; do
    if [ ! -f "$file" ]; then
        if [ -d "$file" ]; then
            for sub in "$file"/*; do
                if [ -f "$sub" ]; then
                    case "$sub" in
                        *.go|*.java|*.kt|*.cs)
                            "$0" "$sub" || found=1
                            ;;
                    esac
                fi
            done
            continue
        fi
        echo "error: file not found: $file" >&2
        exit 2
    fi

    case "$file" in
        *.go)
            # SK013-R02: wg.Add inside goroutine
            awk '
                BEGIN { in_go = 0; brace = 0; }
                /go[[:space:]]+func[[:space:]]*\(/ { in_go = 1; }
                in_go {
                    for (i = 1; i <= length($0); i++) {
                        ch = substr($0, i, 1);
                        if (ch == "{") brace++;
                        else if (ch == "}") {
                            brace--;
                            if (brace <= 0) in_go = 0;
                        }
                    }
                    if (/[A-Za-z0-9_]+\.Add[[:space:]]*\(/) {
                        print FILENAME ":" NR ": SK013-R02 sync.WaitGroup.Add called inside goroutine body";
                    }
                }
            ' "$file" && res=0 || res=1
            if [ -n "$(awk '
                BEGIN { in_go = 0; brace = 0; found = 0; }
                /go[[:space:]]+func[[:space:]]*\(/ { in_go = 1; }
                in_go {
                    for (i = 1; i <= length($0); i++) {
                        ch = substr($0, i, 1);
                        if (ch == "{") brace++;
                        else if (ch == "}") {
                            brace--;
                            if (brace <= 0) in_go = 0;
                        }
                    }
                    if (/[A-Za-z0-9_]+\.Add[[:space:]]*\(/) {
                        print FILENAME ":" NR ": SK013-R02 sync.WaitGroup.Add called inside goroutine body";
                        found = 1;
                    }
                }
                END { exit(found ? 1 : 0); }
            ' "$file")" ]; then
                awk '
                    BEGIN { in_go = 0; brace = 0; }
                    /go[[:space:]]+func[[:space:]]*\(/ { in_go = 1; }
                    in_go {
                        for (i = 1; i <= length($0); i++) {
                            ch = substr($0, i, 1);
                            if (ch == "{") brace++;
                            else if (ch == "}") {
                                brace--;
                                if (brace <= 0) in_go = 0;
                            }
                        }
                        if (/[A-Za-z0-9_]+\.Add[[:space:]]*\(/) {
                            print FILENAME ":" NR ": SK013-R02 sync.WaitGroup.Add called inside goroutine body";
                        }
                    }
                ' "$file"
                found=1
            fi

            # SK013-R03: Lock without defer
            if grep -nE '\.(Lock|RLock)\(\)' "$file" | grep -v 'defer' >/dev/null 2>&1; then
                # Check whether defer Unlock appears within the next lines
                awk '
                    /\.(Lock|RLock)\(\)/ && !/defer/ {
                        lock_line = NR;
                        lock_text = $0;
                        has_defer = 0;
                        for (j = 1; j <= 10; j++) {
                            if ((getline next_line) > 0) {
                                if (next_line ~ /defer .*\.(Unlock|RUnlock)\(\)/) {
                                    has_defer = 1;
                                    break;
                                }
                            }
                        }
                        if (!has_defer) {
                            print FILENAME ":" lock_line ": SK013-R03 Lock without matching defer Unlock";
                        }
                    }
                ' "$file" && true
                lines_r03="$(awk '
                    /\.(Lock|RLock)\(\)/ && !/defer/ {
                        lock_line = NR;
                        has_defer = 0;
                        for (j = 1; j <= 10; j++) {
                            if ((getline next_line) > 0) {
                                if (next_line ~ /defer .*\.(Unlock|RUnlock)\(\)/) {
                                    has_defer = 1;
                                    break;
                                }
                            }
                        }
                        if (!has_defer) {
                            print FILENAME ":" lock_line ": SK013-R03 Lock without matching defer Unlock";
                        }
                    }
                ' "$file")"
                if [ -n "$lines_r03" ]; then
                    echo "$lines_r03"
                    found=1
                fi
            fi
            ;;
        *.cs)
            # SK013-R11: async void outside event handlers
            lines_r11="$(awk '
                /async[[:space:]]+void[[:space:]]+[A-Za-z0-9_]+/ && !/EventArgs/ && !/sender/ {
                    print FILENAME ":" NR ": SK013-R11 async void method outside UI event handler";
                }
            ' "$file")"
            if [ -n "$lines_r11" ]; then
                echo "$lines_r11"
                found=1
            fi

            # SK013-R12: .Result or .Wait() sync-over-async blocking
            lines_r12="$(awk '
                /\.(Result|Wait\(\)|GetAwaiter\(\)\.GetResult\(\))/ {
                    print FILENAME ":" NR ": SK013-R12 Synchronous blocking on Task (.Result or .Wait)";
                }
            ' "$file")"
            if [ -n "$lines_r12" ]; then
                echo "$lines_r12"
                found=1
            fi
            ;;
    esac
done

if [ "$found" -ne 0 ]; then
    exit 1
fi

exit 0
