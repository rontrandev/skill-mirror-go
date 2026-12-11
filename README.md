# Skill Mirror

A desktop app for organizing agent skills. Add source folders to load skills and select the ones you want to share. A skill is an immediate child folder containing a `SKILL.md` file; linked skill folders are supported. The My skills page shows all discovered skills grouped by source; use Refresh all to reload them after their contents change. Source paths are saved locally in the app's webview; selections reset on restart according to the Settings preference. Removing a source only removes it from the app and never deletes files.

Add destination folders and select which ones should receive skills. Destination paths and selections are saved locally. Removing a destination only removes it from the app and never deletes files. Copy sends the selected skills to each selected destination. Existing entries with the same name are skipped and reported; no files are overwritten. Nested symbolic links are copied as links. Mirror creates a symbolic link for each selected skill in each selected destination. Changes through either location affect the same files; moving or deleting the source can break the link. Existing entries are never replaced, and an existing link to the same source is reported as already mirrored. Links persist after the app closes or a folder is removed from the workspace. Creating symbolic links may require extra privileges on Windows. The Activity page records copy and mirror runs locally in the app’s webview, including individual outcomes. Runs from before activity tracking was added cannot be recovered. Settings lets you choose the default action and whether newly discovered skills are selected; preferences are stored locally.

## Run

Install Go and the Wails v2 CLI, along with the [Wails platform prerequisites](https://wails.io/docs/gettingstarted/installation), then run:

```sh
wails dev
```

To build a desktop application, run `wails build`.

## Releases and updates

GitHub Actions builds Linux x64, Windows x64, macOS Apple Silicon and macOS Intel packages. Pull requests and pushes to `main` produce downloadable workflow artifacts. Pushing a stable tag such as `v1.2.3` builds all four packages and publishes them as a GitHub release. Release builds embed the tag and GitHub repository; local builds report `dev` and cannot check for upgrades.

In Settings, use **Check for updates**. When a newer stable release is available, **Update app** asks for confirmation, then downloads the matching package, verifies GitHub's SHA-256 asset digest, and restarts the app. The app must be installed in a writable location. Updates require a public GitHub release and network access. If replacement or launch fails, the updater attempts to restore the previous version. Release artifacts are not code-signed or notarized by this workflow; platform security prompts may apply.

Existing macOS installations from releases that used ZIP packages must download and install the first DMG release manually; subsequent updates can use the in-app updater.

Linux needs GTK 3 and WebKit2GTK 4.1 runtime libraries. Windows may require the WebView2 runtime. macOS packages are built for macOS 11 or newer. Open the downloaded DMG and move **Skill Mirror.app** to Applications. If macOS reports that the app is damaged or cannot be opened, run the following in Terminal and then open the app again:

```sh
xattr -dr com.apple.quarantine /Applications/Skill\ Mirror.app
```
