.PHONY: all build test check fmt clean

all: check test build

build:
	cargo build --release --locked

test:
	cargo test --locked

check:
	cargo fmt --check
	cargo clippy --locked --all-targets -- -D warnings

fmt:
	cargo fmt

clean:
	cargo clean
