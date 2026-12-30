//! Build script: compiles the proto contract (`engine/proto/`) into Rust code
//! via tonic-prost-build. The `.proto` file is the single source of truth.

fn main() -> Result<(), Box<dyn std::error::Error>> {
    tonic_prost_build::configure()
        .build_server(true)
        .build_client(true)
        .compile_protos(&["proto/normalization.proto"], &["proto"])?;
    Ok(())
}
