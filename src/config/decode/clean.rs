pub fn rm_comments(source : &str) -> String {
    let mut result = String::new();

    for line in source.lines() {
        let line = line.trim();
        if line.starts_with("//") {
            continue;
        }
        
        result.push_str(line.split("//").next().unwrap().trim());
        result.push('\n');
    }

    return result
}