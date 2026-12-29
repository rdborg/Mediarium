# Foldable and dual-screen phones

When you install Mediarium on your home screen, the page fills the whole screen. It is drawn under the strip that holds the clock, signal and battery, so no black bar is left at the top. No button or text sits under those icons. The page uses the safe area (the free space that the phone reports) to stay clear of them.

## The foldable layout

On a phone that opens into a near-square screen, the top strip has room to spare. With the foldable layout on:

- **Held upright:** the header (menu, search, theme and profile) sits in the top strip, next to the clock and battery icons, instead of below them.
- **Held sideways:** the system icons sit at the right. A panel down that side, under the icons, holds the profile and theme buttons and the tool buttons (players, help, report a problem, GitHub, support). The header keeps its room for the title and search. On the closed outer screen the panel is too short for the tool buttons, so they stay at the bottom of the menu.

The layout follows the phone when you turn it or open and close the fold. The closed outer screen gets the same layout as the open one. After a turn or a fold, the page measures the screen again for a few seconds, because the phone is slow to report the free space. If a black bar stays at the top or the right, or an empty strip stays under the bottom bar, close the app and open it again.

## Settings

Settings > Basics > General > Foldable and dual-screen:

- **Foldable layout:** Automatic (the default) turns it on in two cases. One is when the installed app runs on a near-square screen that shows a system strip. The other is an iPhone with a near-square screen (it draws its clock group without reporting a safe area). On forces it on. Off keeps the normal layout. The choice is kept in this browser, so you can set it differently on each device.
- **Space kept free for the system icons:** two sliders, one for the top strip (the width taken by the clock, signal and battery) and one for the side strip (the height taken by them). If the icons touch a button, move the slider until they don't.
- **Facts about your screen:** a short list under the sliders. It shows the layout in use (Foldable or Normal), the screen and window size, the pixel ratio, the safe area (top, right, bottom, left) and whether the app is installed. If something looks wrong on your phone, send these numbers with your report.

## Notes

- If a black bar is still left at the top when the phone is held upright, remove the app from the home screen and add it again. The phone only reads the setting that draws the page under the strip when the app is added.
- Automatic cannot tell every foldable from every tablet. If it picks wrong, set it to On or Off. Once a phone has shown a system strip in any posture, it is treated as a foldable in the other postures too, even when one of them reports no strip.
- The light look keeps a dark band behind the system icons, because they are white.
- I could only test this on a few screens. Tell me how it looks on yours. Post on Reddit or GitHub, with a screenshot of the list above.
