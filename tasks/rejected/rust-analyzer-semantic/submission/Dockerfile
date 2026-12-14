FROM public.ecr.aws/d3j8x8q7/olympus-base-rust:latest

WORKDIR /app
COPY . .

# rust-toolchain.toml pins 1.100.0 with clippy and rustfmt. rust-analyzer and
# rust-src are added so its highlighting can be compared offline.
RUN rustup toolchain install 1.100.0 --profile minimal \
        --component clippy,rustfmt,rust-analyzer,rust-src \
    && cargo --version && rust-analyzer --version

# Download every crate in Cargo.lock.
RUN cargo fetch --locked

# Pre-build the workspace test binaries so later test runs only recompile what
# changes.
RUN cargo test --workspace --locked --no-run

# Some unpacked crate sources are readable only by root; tests also run as a
# regular user.
RUN chmod -R a+rX /opt/cargo

ENV CARGO_NET_OFFLINE=true

CMD ["/bin/bash"]
