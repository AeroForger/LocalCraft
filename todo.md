1. [X] Create `backend/internal/platform/paths.go` with `DataDir()`
2. [X] Create `backend/internal/platform/paths_test.go` to check the Linux and Windows paths
3. [X] Create `backend/internal/config/config.go` with settings load and save
4. [X] Save config to `DataDir()/config.json`
5. [X] Add defaults: data dir, default RAM, default Java path
6. [X] Create `backend/internal/config/config_test.go`
7. [ ] Create `backend/internal/download/download.go` with a basic HTTP downloader
8. [ ] Add checksum verification (SHA-1 or SHA-256) to `download.go`
9. [ ] Add progress reporting to `download.go`
10. [ ] Create `backend/internal/servers/servers.go` with a `Server` struct
11. [ ] Save each server to `DataDir()/servers/<name>/localcraft.json`
12. [ ] List servers by reading `DataDir()/servers/`
13. [ ] Create `backend/internal/cores/cores.go` with a `Core` interface (`Install`, `LaunchArgs`)
14. [ ] Create `backend/internal/cores/vanilla.go` and download the server jar from Mojang's version manifest
15. [ ] Write `eula.txt` with `eula=true` only after the user accepts it in the UI
16. [ ] Create `backend/internal/java/java.go` to detect an installed JDK
17. [ ] Map Minecraft versions to required Java versions in `java.go`
18. [ ] Create `backend/internal/process/process.go` with start and stop
19. [ ] Pipe stdout and stderr from the server into a channel
20. [ ] Send `stop` through stdin and wait for exit before killing the process
21. [ ] Add restart as stop followed by start
22. [ ] Create `backend/internal/api/api.go` with HTTP routes for list, create, start, stop, restart
23. [ ] Add a WebSocket route at `/ws/console/{id}` that streams console lines
24. [ ] Create `backend/cmd/localcraft/main.go` to load config and start the HTTP server
25. [ ] Open the browser to `localhost` on startup
26. [ ] Create `frontend/src/main.ts` and `frontend/index.html`
27. [ ] Build a server list view in `frontend/src/views/`
28. [ ] Build the create-server wizard in `frontend/src/views/`
29. [ ] Build the dashboard with Start, Stop, Folder, and Restart buttons
30. [ ] Build the console tab in `frontend/src/components/`
31. [ ] Build the settings tab in `frontend/src/views/`
32. [ ] Add `.gitkeep` to empty folders, or delete them
33. [ ] Add `.gitignore` with the entries from earlier
34. [ ] Move anything from `scratch/` i want to keep into the right package
35. [ ] Create `backend/internal/modrinth/client.go` with search and version lookup
36. [ ] Add the mods/plugins tab in the dashboard, hidden for Vanilla
37. [ ] Create `packaging/linux/install.sh` to download the binary
38. [ ] Create the Windows installer script in `packaging/windows/`
39. [X] Make the logo
40. [ ] Write a README with install and run steps


P.S:

`X` means Completed and `-` means currently in progress

DataDir() is a path from `backend/internal/platform/paths.go`, it refers to `~/.localcraft/` or `APPDATA/localcraft` 