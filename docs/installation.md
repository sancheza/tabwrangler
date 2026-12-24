# Installation Guide

Setup steps after you have a TabWrangler binary. To get the binary, see [Quick Start](../README.md#3-quick-start--installation).

## 1. Register Native Messaging Host

Objective: Register TabWrangler with the host operating system and browsers so companion extensions can establish local IPC communication.

Run the `setup` subcommand:

**macOS / Linux:**
```bash
./tabwrangler setup
```

**Windows (Command Prompt or PowerShell):**
```cmd
.\tabwrangler.exe setup
```

Expected output:
```text
[INFO] Configuring Native Messaging host for TabWrangler...
[OK] Installed persistent binary: C:\Users\<Username>\AppData\Local\TabWrangler\tabwrangler.exe
[OK] Chrome native messaging manifest installed: C:\Users\<Username>\AppData\Local\TabWrangler\NativeMessagingHosts\com.tabwrangler.bridge.json
[OK] Firefox native messaging manifest installed: C:\Users\<Username>\AppData\Roaming\Mozilla\NativeMessagingHosts\com.tabwrangler.bridge.json
[INFO] Registering Native Messaging hosts in Windows Registry...
[OK] Registered Google\Chrome across 32-bit & 64-bit Windows Registry views
[OK] Registered Mozilla across 32-bit & 64-bit Windows Registry views
[OK] Copied extension directory to Windows clipboard: C:\Users\<Username>\AppData\Local\TabWrangler\extension
[OK] Setup complete. Load the extension from the 'extension/' directory into your browsers.
```

The setup command places the binary into a persistent application directory (`%LOCALAPPDATA%\TabWrangler\` on Windows) and copies the path to the `extension/` folder directly to your clipboard.

## 2. Load Companion Extension into Browsers

Objective: Install the unpacked Manifest V3 companion extension in your browser.

### Google Chrome:
1. Open Chrome and navigate to `chrome://extensions`.
2. Toggle on **Developer mode** in the top right corner.
3. Click the **Load unpacked** button in the top left header.
4. Select the `extension/` folder in the file dialog (or paste the path already on your clipboard into the folder selection bar).
5. Confirm that **TabWrangler Companion** appears in your extension list with no error badges.

> [!NOTE]
> Chrome may show the warning `'background.scripts' requires manifest version of 2 or lower`. It is harmless. The manifest lists both `service_worker` (used by Chrome) and `scripts` (used by Firefox) so one extension folder works in every browser. Each browser ignores the key it does not support.

### Mozilla Firefox:

Release Firefox keeps an extension across restarts only when it is a Mozilla-signed `.xpi`.

**Starting Host & Directory:** the repository root, on a machine with Node.js.

**Prerequisite:** addons.mozilla.org API credentials (**Tools > Manage API Keys** in the add-on developer hub), stored in `.env` in the repository root:

| Variable | Value |
|---|---|
| `WEB_EXT_API_KEY` | JWT issuer from the API Keys page |
| `WEB_EXT_API_SECRET` | JWT secret from the API Keys page |

> [!WARNING]
> `.env` holds credentials. It is listed in `.gitignore`; never commit it.

1. Sign the extension:
   ```bash
   make sign-firefox
   ```
   Expected output:
   ```text
   Signed file(s) in dist/:
   dist/<id>-1.0.22.xpi
   ```
   The signed file is stored in `dist/` at the repository root, named `<id>-<version>.xpi`. Mozilla can take from minutes to hours to approve a submission; the command waits.
   > Each signing run needs a new `version` in `extension/manifest.json`. If the command times out while Mozilla is still reviewing, download the signed `.xpi` from the version's row on `https://addons.mozilla.org/developers/addons` and save it in `dist/`.
2. Open the signed file's folder:
   ```bash
   open dist
   ```
3. In Firefox, open `about:addons`.
4. Click the gear icon, choose **Install Add-on From File...**, and select `dist/<id>-<version>.xpi`.
5. Click **Add** in the permission prompt.
6. Confirm that **TabWrangler Companion** appears in the extension list. It stays after Firefox restarts.

> **Temporary load (development):** open `about:debugging#/runtime/this-firefox`, click **Load Temporary Add-on...**, and select `extension/manifest.json`. Firefox removes the add-on at the next restart.

> [!NOTE]
> Firefox shows the warning `Warning processing key: An unexpected property was found in the WebExtension manifest`. It is harmless. The `key` entry fixes the Chrome extension ID, and Firefox ignores it.

### Apple Safari:
No extension installation is needed. Safari tabs are read and controlled directly via macOS AppleScript automation. If prompted on first launch, click **OK** in macOS System Settings to grant automation permission.

## 3. Launch for the First Time

Objective: Launch the interactive terminal UI and inspect your tabs.

Execute the binary from your terminal:

**macOS / Linux:**
```bash
./tabwrangler
```

**Windows:**
```cmd
.\tabwrangler.exe
```

Expected interface:
```text
  TabWrangler v1.0.22                    Tabs: 24 (Filtered: 24)  Selected: 0  Sort: Domain ↑
  [0] ALL (24)   [1] CHROME (14)   [2] FIREFOX (10)   [3] SAFARI (0)

  BROWSER   WINDOW   TAB   TITLE                                  DOMAIN             RAM       CPU      LAST USED
  ● Chrome  win:1    #1    GitHub - sancheza/tabwrangler          github.com         ~142 MB   0.2%     2m ago
  ● Chrome  win:1    #2    Pull Requests · sancheza/tabwrangler   github.com         ~128 MB   0.0%     14m ago
  ● Firefox win:1    #1    Python Documentation                   docs.python.org    ~94 MB    0.0%     1h ago
  ...
  ─────────────────────────────────────────────────────────────────────────────────────────────────────────────
  [Enter/f] Focus   [h] Hibernate   [c] Close   [u] Undo   [/] Filter   [s] Sort   [t] Internal   [r] Refresh   [q] Quit
```

