# LANovo

**Custom Home Assistant firmware for Lenovo Smart Displays. No Google.**

<a href="https://github.com/ygelfand/LANovo/stargazers"><img src="https://img.shields.io/github/stars/ygelfand/LANovo?style=for-the-badge&label=Stars&color=d6a102" alt="Stars"></a>
<a href="https://github.com/ygelfand/LANovo/releases"><img src="https://img.shields.io/github/downloads/ygelfand/LANovo/total?style=for-the-badge&label=Downloads&color=e8604c" alt="Downloads"></a>
<a href="https://github.com/ygelfand/LANovo/releases/latest"><img src="https://shields.io/github/v/release/ygelfand/LANovo?style=for-the-badge&color=5da3a6" alt="Version"></a>
<a href="https://github.com/ygelfand/LANovo/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/ygelfand/LANovo/ci.yml?style=for-the-badge&label=Build&color=3fbf5f" alt="Build"></a>
<a href="https://buymeacoffee.com/ygelfand"><img src="https://img.shields.io/badge/Buy_me_a_coffee-ffdd00?style=for-the-badge&logo=buymeacoffee&logoColor=000" alt="Buy me a coffee"></a>
<a href="https://discord.gg/efWnv89pg2"><img src="https://img.shields.io/discord/1558296703294115912?style=for-the-badge&logo=discord&logoColor=fff&label=Discord&color=5865f2" alt="Join the community on Discord"></a>
<a href="https://www.lanovo.link"><img src="https://img.shields.io/badge/Docs-www.lanovo.link-2f8cff?style=for-the-badge" alt="Documentation"></a>

<p align="center">
  <img src="assets/readme/family.jpg" alt="Lenovo, JBL and Echo devices on a desk, all running LANovo or EchoLocal" width="830">
</p>

## Runs on

| Device                   | Codename  | OS                 |
| ------------------------ | --------- | ------------------ |
| Lenovo Smart Display 10  | blueberry | Android Things 8.x |
| Lenovo Smart Display 8   | amber     | Android Things 8.x |
| Lenovo Smart Display 7   | ivy       | Android Things 8.x |
| JBL Link View            | opal      | Android Things 8.x |
| Lenovo ThinkSmart View   | penghu    | Android 8.x        |
| Lenovo Smart Clock Gen 1 | cube      | Android Things 8.x |
| Lenovo Smart Clock 2     | helios    | Android 10         |

Have an Echo? See [EchoLocal](https://github.com/ygelfand/echolocal). The two work together.

**[Install it](#installing)** · [Gallery](https://www.lanovo.link/use/gallery/) · [Documentation](https://www.lanovo.link)

## Watch

YouTube, Twitch, Plex, Jellyfin, Stremio and IPTV run on the display itself. You can also cast to it
from your phone, mirror an iPhone, iPad or Mac, or send what's playing to a TV.

<p align="center">
  <img src="assets/readme/video.webp" alt="Big Buck Bunny playing full screen" width="400">
  <img src="docs/src/assets/screens/app-youtube.webp" alt="The YouTube app" width="400">
</p>

## Listen

Music Assistant with its library, search and speaker groups, Chromecast, Bluetooth in both directions,
internet radio, and a sound machine for the night.

<p align="center">
  <img src="docs/src/assets/screens/app-media-demo.webp" alt="The player with cover art and the queue" width="720">
</p>

## Run the house

Lights, cameras, doorbells with two-way audio, thermostats and the alarm panel, all from Home
Assistant. Put your own Home Assistant dashboard on the screen, or use a built-in one:
[Native, Tessera or Rings](https://www.lanovo.link/use/dashboards/).

<p align="center">
  <img src="assets/readme/ha-dashboard.webp" alt="A Home Assistant dashboard on the display, with lights, climate, doors, the alarm, weather, music and a vacuum" width="720">
</p>

## Call another room

Video calls between any two displays, Lenovo or Echo, over your own network. A Smart Clock has no
camera, so it only shows the other side. Echo Dots are audio only. You can also broadcast to every
room at once.

<p align="center">
  <img src="docs/src/assets/screens/intercom-rooms.webp" alt="The Intercom page, with a card for each room and buttons to call it with audio or video" width="720">
</p>

## Talk to it

Say a wake word and your own Assist pipeline answers. Run two assistants with different wake words, and
let it recognize who is speaking.

33 animated visuals react while it listens, answers or plays music:

<p align="center">
  <a href="https://www.lanovo.link/use/visuals/"><img src="assets/readme/ink-in-water.webp" alt="The Ink in Water visual" width="265"></a>
  <a href="https://www.lanovo.link/use/visuals/"><img src="assets/readme/neon-sign.webp" alt="The Neon Sign visual" width="265"></a>
  <a href="https://www.lanovo.link/use/visuals/"><img src="assets/readme/orb.webp" alt="The Orb visual" width="265"></a>
</p>

## And a lot more

- A family calendar, shopping list, weather radar, and recipes from Mealie
- Alarms that wake you with light, and timers
- Your photos from Immich or Google Photos
- 21 clock faces, nine styles and eighteen color themes
- The display's camera in Home Assistant, Frigate or Blue Iris
- A Bluetooth proxy for Home Assistant
- Every setting in a browser, with live control of the screen

New features land all the time. See the
[latest release](https://github.com/ygelfand/LANovo/releases/latest).

## The optional integration

Most of this works with stock Home Assistant. Voice match, the Music app, live video from Home
Assistant cameras, and calls by voice or from a dashboard need the integration.

The
[EchoLocal integration](https://github.com/ygelfand/echolocal-ha) (HACS), shared with our sister
project, adds a card for each display with its screen drawn live, a dashboard with every display
and Echo, Fleet to compare settings across devices and copy them from one to the others, calls from
a dashboard, turn history with recordings, a wake word library, custom tones, groups and a health
view. See [The EchoLocal integration](https://www.lanovo.link/start/integration/).

## Installing

You need an unlocked display connected over USB. Follow the XDA guide for the
[Smart Display 8/10 and JBL Link View](https://xdaforums.com/t/lenovo-smart-display-8-10-amber-blueberry-avb-bootloader-unlock-firmware.4472049/)
or the
[Smart Display 7](https://xdaforums.com/t/cd-17302f-lenovo-smart-display-7-ivy-avb-bootloader-unlock-firmware.4472041/)
and flash the **Android 8.1 Debug Firmware**. The ThinkSmart View is flashed whole over EDL with
LANovo's boot image; see [ThinkSmart View](https://www.lanovo.link/start/before/#thinksmart-view), or join the
community on [Discord](https://discord.gg/efWnv89pg2) for help. The Smart Clock is unlocked with its
[XDA guide](https://xdaforums.com/t/lenovo-smart-clock-bootloader-avb-unlock-firmware-region-changer-kernel-source.4130295/)
and installed from fastboot with `lanovo install --board cube`; see
[Smart Clock](https://www.lanovo.link/start/before/#smart-clock). The Smart Clock 2 is unlocked with
mtkclient and installed the same way with `--board helios`; see
[Smart Clock 2](https://www.lanovo.link/start/before/#smart-clock-2).

Then download `lanovo` from the [releases page](https://github.com/ygelfand/LANovo/releases):

```sh
lanovo install --name kitchen
```

It checks the display, installs LANovo, and asks for your Wi‑Fi if the display isn't on a network
yet. It then shows up in Home Assistant, with a code on screen to pair it.

<p align="center">
  <img src="assets/readme/sd10-onboard.jpg" alt="A Smart Display 10 showing a code to add it to Home Assistant" height="260">
</p>

The full guide is at [www.lanovo.link](https://www.lanovo.link).

## Building it yourself

```sh
make build             # lanovo, lanovod and its native helpers
make dist              # lanovod, then lanovo carrying it
make install-lanovod   # build, install, and restart it on a connected display
```

## How it fits together

- **lanovod** runs on the display: the screen, the audio, the camera, the radios, the wake word
  engines, the conversation, and an ESPHome native API server. It is one static Go binary with no
  cgo.
- **lanovo** is the host CLI: checking, installing, Wi‑Fi and pairing.
- **[libcountertop](https://github.com/ygelfand/libcountertop)** holds the features LANovo shares
  with [EchoLocal](https://github.com/ygelfand/echolocal).
- **[go-esphome-device](https://github.com/ygelfand/go-esphome-device)** implements the device half of
  the ESPHome protocol, including the voice satellite and Bluetooth proxy.

## License

AGPL-3.0. See [LICENSE](LICENSE).
