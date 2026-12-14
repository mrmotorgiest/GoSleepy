impl Flist {
    pub fn add_file(&mut self, path: String, ftype: i16, content: String) {
        let file = RawFile {
            path,
            ftype,
            content
        };
        self.files.push(file);
    }
    pub fn remove_file(&mut self, path: &str) {
        self.files.retain(|file| file.path != path);
    }

    pub fn sort_files(&mut self) {
        self.files.sort_by(|a, b| a.ftype.cmp(&b.ftype));
    }
}