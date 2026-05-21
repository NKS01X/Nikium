const vscode = require('vscode');
const { LanguageClient } = require('vscode-languageclient/node');
const path = require('path');
const fs = require('fs');

let client;

function activate(context) {
    const config = vscode.workspace.getConfiguration('nikium');
    let binaryPath = config.get('binaryPath') || 'nikium';

    // Resolve local binary in open workspace folders if no custom path is configured
    if (binaryPath === 'nikium') {
        const workspaceFolders = vscode.workspace.workspaceFolders;
        if (workspaceFolders) {
            for (const folder of workspaceFolders) {
                const localBinary = path.join(folder.uri.fsPath, 'nikium');
                if (fs.existsSync(localBinary)) {
                    binaryPath = localBinary;
                    break;
                }
            }
        }
    }

    const serverOptions = {
        run: { command: binaryPath, args: ['--lsp'] },
        debug: { command: binaryPath, args: ['--lsp'] }
    };

    const clientOptions = {
        documentSelector: [{ scheme: 'file', language: 'nikium' }],
        synchronize: {
            fileEvents: vscode.workspace.createFileSystemWatcher('**/*.nik')
        }
    };

    client = new LanguageClient(
        'nikiumLanguageServer',
        'Nikium Language Server',
        serverOptions,
        clientOptions
    );

    client.start();
}

function deactivate() {
    if (!client) {
        return undefined;
    }
    return client.stop();
}

module.exports = {
    activate,
    deactivate
};
