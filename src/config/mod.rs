mod load;
pub struct Config {
    pub root: Package,
    pub rpath: String
}

pub struct Package {
    pub variables: Vec<Box<dyn std::any::Any>>,
}

impl Config {
    pub fn new(rpath: &str) -> Config {
        Config {
            root: Package {
                variables: Vec::new()
            },
            rpath: String::from(rpath)
        }
    }
}