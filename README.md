# GoSleepy
An open source music software , made in rust with an emphasis on customization.
Made by MrMotorgiest in 2026.

# Build instructions

Install Rust, then build the project from its root directory:

```sh
cargo build
```

To build and run it in one step, use `cargo run`.

## Hyprland

For the Splash screen to work properly update ur hyprland config with the following
```
hl.window_rule({
    name = "gosleepy-splash",
    match = {
        title = "^GoSleepy Splash$",
    },

    float = true,
    size = { 400, 400 },
    center = true,
    opacity = "1 override 1 override",
})
```
