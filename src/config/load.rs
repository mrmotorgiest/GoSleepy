use crate::config::Config;

#[path = "decode/parse.rs"]
mod parse;

impl Config {
    pub fn load(&mut self, path: &str) {
        let contents = std::fs::read_to_string(path);
        self.root.children.push(parse::parse(&contents.unwrap())); 
    }
}
