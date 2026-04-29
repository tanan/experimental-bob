.PHONY: gen test

gen:
	go run github.com/stephenafamo/bob/gen/bobgen-sql@latest -c bobgen.yaml

test:
	go test ./...
