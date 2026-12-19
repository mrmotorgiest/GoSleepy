pub fn check_path(path: &str) {
    let path = std::path::Path::new(path);

    println!("checking path...");
    if !path.exists() {
        panic!("path or file not found: {}", path.display());
    }
    if !path.is_file() {
        panic!("file not found: {}", path.display());
    }
    println!("file found");
}