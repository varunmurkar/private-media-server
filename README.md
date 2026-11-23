# MPD/MPC/RMPC TUI Installer & Configurator

A Go-based Terminal User Interface (TUI) application for installing and configuring MPD (Music Player Daemon), MPC (Music Player Client), and RMPC (Rusty Music Player Client) with a Spotify-like experience.

## Features

### Core Playback Features
- ✅ **Gapless Playback** - Seamless transitions between tracks
- ✅ **Crossfade** - Smooth audio transitions between songs
- ✅ **ReplayGain** - Automatic volume normalization for consistent playback
- ✅ **Bit-perfect Output** - High-fidelity audio reproduction
- ✅ **Multi-format Support** - MP3, FLAC, Ogg Vorbis, Opus, WAV, AAC, APE, and more

### Visual & Interface Features
- ✅ **Album Art Display** - Using Kitty/Ghostty image protocols (Sixel/iTerm2 as fallback)
- ✅ **Synchronized Lyrics** - Real-time lyrics display that scrolls with playback
- ✅ **Customizable TUI** - Configurable layouts, themes, and keybindings via RMPC

### Advanced Music Management
- ✅ **Smart Playlists** - Advanced search and playlist management
- ✅ **Music Library Database** - Automatic metadata indexing (ID3, Vorbis Comments, MP4)
- ✅ **YouTube Playback** - Stream music directly from YouTube (via RMPC)
- ✅ **Multiple Music Directories** - Support for separate Music/Videos/Podcasts folders

### Network & Remote Features
- ✅ **Remote Control** - Network-based playback control (IPv4/IPv6)
- ✅ **Multi-Client Sync** - MPD tracks playback across clients (RMPC on desktop, VLC/other clients on mobile)
- ✅ **Client State Sharing** - Server communicates playback state to all connected clients
- ✅ **HTTP Streaming** - Play network audio streams
- ✅ **Zeroconf/Avahi** - Automatic network service discovery

### Audio Enhancement
- ✅ **Output Management** - Configure audio outputs (ALSA, PulseAudio, PipeWire)
- ✅ **EasyEffects Integration** - Configure EasyEffects for advanced audio processing
- ✅ **IRS File Generation** - Generate Impulse Response files for Convolver effects to optimize output quality

### Additional Features
- ✅ **Play Statistics** - Track play counts using RMPC's native support (on_song_change scripts and stickers)
- ✅ **Buffering** - Prevent audio skipping on high system load

### Quality-of-Life Features
- ✅ **Post-Installation Dashboard** - TUI dashboard showing config status, service health, and quick edit options
- ✅ **Web Interface Integration** - Optional setup of myMPD or Rompr for web-based control
- ✅ **Automatic Database Updates** - Watch directories for changes and auto-update MPD database
- ✅ **Backup & Restore** - Configuration backup/restore functionality
- ✅ **Audio Profile Switching** - Quick switching between audio profiles (headphones, speakers, etc.)
- ✅ **Quiet Hours** - Automatic volume limiting during configured time periods
- ✅ **Metadata Editor** - Integrated ID3/Vorbis tag editing within TUI


> [!NOTE]
> **Intentionally Excluded Features**
>
> The following features are intentionally not included (non-goals):
> - Cloud sync/library (local and local network only)
> - AI-based recommendations
> - Collaborative playlists  
> - Social features (friend activity, sharing)
> - Spotify streaming service integration

## Installation

> [!NOTE]
> **Implementation Status**
>
> This is a working prototype with core features implemented:
> - ✅ **TUI Framework** - Fully functional Bubble Tea interface
> - ✅ **Directory Picker** - Modal file browser for selecting music/video/podcast folders
> - ✅ **Feature Selection** - Toggle optional features (Web UI, EasyEffects, Network Access)
> - ✅ **Auto-Detection** - Package manager, audio backend, terminal emulator
> - ✅ **Configuration Generators** - MPD and RMPC config file creation
> - ✅ **Installer Modules** - MPD, MPC, RMPC installation logic
>
> **Not Yet Wired Up** (framework ready, needs integration):
> - ⏳ Actual installation execution
> - ⏳ EasyEffects installation and configuration
> - ⏳ Web interface installation (myMPD/Rompr)
> - ⏳ Dashboard service monitoring
> - ⏳ Backup/restore functionality
> - ⏳ Metadata editor
> - ⏳ File system watcher

```bash
# Clone the repository
git clone <repo-url>
cd private-media-server

# Build the application
go build -o mpd-installer

# Run the installer
./mpd-installer
```

## Usage

1. **Run the TUI application**
   ```bash
   ./mpd-installer
   ```

2. **Select music directories** - Use the modal file browser to choose folders for Music, Videos, Podcasts

3. **Choose optional features** - Toggle checkboxes for:
   - Web interface (myMPD/Rompr)
   - EasyEffects audio processing

4. **Configure options** - The installer will auto-detect your system and present configuration options:
   - Terminal emulator (Kitty/Ghostty) for album art
   - Audio backend (PulseAudio/PipeWire/ALSA)
   - Network access for multi-client support

5. **Install packages** - The installer will:
   - Auto-detect your package manager
   - Install MPD, MPC, and RMPC
   - Install optional components (web UI, EasyEffects)
   - Generate configuration files
   - Enable and start services

6. **Use the Dashboard** - After installation, access the post-installation dashboard:
   ```bash
   ./mpd-installer --dashboard
   ```
   
   Dashboard features:
   - 📊 **Service Status** - Monitor MPD and web UI (if installed)
   - ⚙️ **Quick Config** - Edit and restart configurations
   - 💾 **Backup/Restore** - Manage configuration backups
   - ✏️ **Metadata Editor** - Edit music tags and album art
   - 🔄 **Database Update** - Force rescan of music library
   - 🌐 **Web UI Access** - Quick links to web interfaces

7. **Launch RMPC** - Start the music player:
   ```bash
   rmpc
   ```


## Architecture

### Application Structure

- **main.go** - Entry point, initializes Bubble Tea program
- **model.go** - TUI state machine with screens for welcome, directory selection, installation, configuration, and completion
- **styles.go** - Lip Gloss styling for modern TUI appearance

### Installation Modules

- **internal/installer/mpd.go** - MPD installation and service setup
- **internal/installer/mpc.go** - MPC client installation
- **internal/installer/rmpc.go** - RMPC installation from GitHub releases
- **internal/installer/terminal.go** - Kitty/Ghostty detection and installation
- **internal/installer/easyeffects.go** - EasyEffects installation and IRS file generation
- **internal/installer/webui.go** - myMPD or Rompr web interface installation

### Configuration Generators

- **internal/config/mpd.go** - Generate `~/.config/mpd/mpd.conf` with optimized settings
- **internal/config/rmpc.go** - Generate `~/.config/rmpc/config.ron` with RMPC configuration
- **internal/config/easyeffects.go** - Generate EasyEffects presets and Convolver settings

### UI Components

- **internal/ui/filepicker.go** - Directory selection using Charm's file picker
- **internal/ui/progress.go** - Installation progress display
- **internal/ui/confirm.go** - Confirmation dialogs
- **internal/ui/dashboard.go** - Post-installation dashboard with service monitoring
- **internal/ui/metadata.go** - ID3/Vorbis tag editor with cover art management

### Utilities

- **internal/util/system.go** - System detection (package manager, audio backend, init system)
- **internal/util/validate.go** - Input validation
- **internal/util/backup.go** - Configuration backup and restore
- **internal/util/watcher.go** - File system monitoring for auto database updates


## Technologies

Built with [Charm](https://charm.sh) libraries:
- **Bubble Tea** - TUI framework with functional Model-Update-View architecture
- **Lip Gloss** - Declarative styling for terminal applications
- **Bubbles** - Reusable TUI components

## Post-Installation

### Dashboard Access

After installation, launch the dashboard for ongoing management:

```bash
# Access the post-installation dashboard
./mpd-installer --dashboard
```

**Dashboard Features:**
- 📊 Real-time service status (MPD, web UI)
- ⚙️ Configuration editor with live reload
- 💾 Backup and restore configurations
- 🔄 Restart services
- 📈 System health monitoring
- ✏️ Metadata tag editor
- 🌐 Quick access to web interfaces

### Verify Installation

```bash
# Check MPD service status
systemctl --user status mpd

# Check MPD connection
mpc status

# Update music database
mpc update

# Launch RMPC TUI
rmpc
```

### Configuration Files

- **MPD**: `~/.config/mpd/mpd.conf`
- **RMPC**: `~/.config/rmpc/config.ron`
- **EasyEffects**: `~/.config/easyeffects/`
- **Backups**: `~/.config/mpd-installer/backups/`

### Multi-Client Setup

MPD is configured for network access, allowing multiple clients to connect:

1. **Desktop**: Use RMPC for full TUI experience with album art and synchronized lyrics
2. **Mobile**: Connect via VLC, M.A.L.P (Android), or other MPD clients using `<server-ip>:6600`
3. **Web Browser**: Access myMPD or Rompr web interface at `http://<server-ip>:8080`

All clients will sync playback state through the MPD server.



## License

[Add your license here]
