# GoSleepy
An open source music software , made on golang with an emphasis on customization.
Made by MrMotorgiest in 2026.

# Build instructions
To build this piece of software you have to make sure you have an golang compiler and an c compiler. <br> 
Then you can install fyne, in case you dont have it installed yet using <br> 
``` go install fyne.io/tools/cmd/fyne@latest ```<br> 
After that run ``` go run . ``` from the main directory for it to run.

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
