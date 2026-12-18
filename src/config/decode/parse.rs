use crate::config::Package;

#[path = "clean.rs"]
mod clean;

pub(super) fn parse(source: &str) -> Package {
    let nsource = clean::rm_comments(source);

    for line in nsource.lines() {
        let line = line.trim();
        if line.is_empty() {
            continue;
        }

        println!("line: {}", line);
    }

    Package::new("root".into())
}