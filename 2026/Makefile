.PHONY: new-day test test-day

new-day:
	./scripts/new-day.sh $(DAY)

test:
	go test ./...

test-day:
	@DAY_PADDED=$$(printf "%02d" "$(DAY)"); \
	cd day-$$DAY_PADDED && go test .

run-day:
	@DAY_PADDED=$$(printf "%02d" "$(DAY)"); \
	cd day-$$DAY_PADDED && go run .
