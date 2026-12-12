mod load;
pub struct Config {
    pub root: Package,
    pub rpath: String
}

pub struct Package {

}

impl Config {
    pub fn new(rpath: &str) -> Config {
        Config {
            root: Package {},
            rpath: String::from(rpath)
        }
    }
}