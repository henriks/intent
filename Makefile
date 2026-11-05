.PHONY: all build test check web test-web fmt clean

all: check test build

build:
	cargo build --release --locked

test:
	cargo test --locked

check:
	cargo fmt --check
	cargo clippy --locked --all-targets -- -D warnings

# Frontend dependencies and Playwright Chromium must be installed first.
web:
	npm --prefix web run build

test-web:
	npm --prefix web test

fmt:
	cargo fmt

clean:
	cargo clean
