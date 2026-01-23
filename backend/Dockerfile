# STAGE 1
FROM rust:1.93.0

WORKDIR /app

COPY . /app

RUN cargo build --release

# STAGE 2
FROM scratch

COPY --from=0 /app/target/release/health-track /app

WORKDIR /app

ENTRYPOINT ["./health-track"]