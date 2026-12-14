mod tools;

pub struct RawFile {
    pub path: String,
    pub ftype: i16,
    pub content: String
}

pub struct Flist {
    pub files: Vec<RawFile>
}

impl Flist {
    pub fn new() -> Self {
        Flist {
            files: Vec::new()
        }
    }
}