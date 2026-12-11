// main struct
pub struct Config {
    root: Package
}

struct Package {}

impl Config {
    //currently placeholder
    fn get(&self , path: &str) -> (&str , &str) {
        return ("1" , "2");
    }
}