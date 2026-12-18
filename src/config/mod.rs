mod load;
pub struct Config {
    pub root: Package,
    pub rpath: String
}

pub struct Package {
    pub name: String,
    pub children: Vec<Package>,
}

//imps
impl Package {
    pub fn new(name: String) -> Self {
        Self {
            name,
            children: Vec::new(),
        }
    }
}

impl Config {
    pub fn new() -> Config {
        Config {
            root: Package::new("root".into()),
            rpath: String::from("nil"),
        }
    }
}