pub struct Config {
    pub root: Package,
    pub rpath: String
}

pub struct Package {
    pub name: String,
    pub values: Vec<Value>,
    pub children: Vec<Package>,
}
pub enum Value {
    Scalar(String),
    Package(Box<Package>),
}

//imps
impl Package {
    pub fn new(name: String) -> Self {
        Self {
            name,
            values: Vec::new(),
            children: Vec::new(),
        }
    }
}

impl Config {
    pub fn new(rpath: &str) -> Config {
        Config {
            root: Package::new("root".into()),
            rpath: String::from(rpath),
        }
    }
}