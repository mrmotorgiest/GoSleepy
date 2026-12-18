pub mod config;

fn main() {
    let mut config = config::Config::new();
    config.load("/home/mrmotorgiest/.config/GoSleepy/main.gsc");//currenly placeholder
}
