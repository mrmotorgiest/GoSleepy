mod config;

fn main() {
    // currently using default path
    let config = config::Config::new("/home/user/.config/GoSleepy/");
    println!("Config rpath: {:?}", config.rpath);
    config.load();
}
