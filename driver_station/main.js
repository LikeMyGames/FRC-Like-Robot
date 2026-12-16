import { app, BrowserWindow, Menu } from 'electron';
import { join } from 'path';
import { spawn } from "node:child_process";
import path from 'node:path';

var childProcess = null;

function createWindow() {
    const win = new BrowserWindow({
        width: 1280,
        height: 800,
        webPreferences: {
            contextIsolation: true,
        },
        // titleBarStyle: 'hidden'
    });
    win.loadFile(join('out', 'index.html'));
}

function runExe(filePath) {
    childProcess = spawn(filePath, {
        windowsHide: true,
        detached: true,
        stdio: 'ignore'
    });

    console.log("started controller file")

    // childProcess = exec(`start ${filePath}`, () => {
    //     if (error) {
    //         reject(error);
    //         return;
    //     }
    //     if (stderr) {
    //         reject(stderr)
    //         return
    //     }
    //     console.log("started controller file")
    //     resolve(stdout);
    // });
}

function closeExe() {
    if (childProcess) {
        childProcess.kill();
    }
}

runExe(path.join(process.cwd(), "ControllerInput", "controller_input.exe"));
app.whenReady().then(createWindow);

app.on('window-all-closed', () => {
    if (process.platform !== 'darwin') {
        app.quit();
    }
    closeExe();
})

const menu = Menu.buildFromTemplate([]);
Menu.setApplicationMenu(menu);