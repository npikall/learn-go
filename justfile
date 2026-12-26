set default-list

alias t := test
alias b := build

# run all tests
test:
    go test ./...

# build all modules
build:
    go build -v ./...

# run the ci suite
ci: build test

# review and approve changed snapshots
review:
    #!/usr/bin/env bash
    for received in $(find . -name '*.received.*'); do
        approved="${received/.received./.approved.}"
        old="$approved"
        [ -f "$old" ] || old=/dev/null
        delta --paging=never "$old" "$received"
        if gum confirm --default=false "Approve this change?"; then
            mv "$received" "$approved"
        fi
    done
