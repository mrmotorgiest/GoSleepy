use crate::config::Config;

#[path = "decode/parse.rs"]
mod parse;

#[path = "dtools/check.rs"]
mod check;

impl Config {
    pub fn load(&mut self, path: &str) {
        println!("loading config from: {}", path);
        check::check_path(path);

        let contents = std::fs::read_to_string(path);
        self.root.children.push(parse::parse(&contents.unwrap())); 
    }
}

