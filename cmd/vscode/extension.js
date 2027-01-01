// Copyright 2026 Kdeps, KvK 94834768. Licensed under the Apache License, Version 2.0.

// The kdeps extension: it starts `kdeps lsp`, sends it the text of each YAML
// file of the editor, and shows the mistakes that it sends back. It uses no
// package, so that kdeps can write it with no build: see `kdeps lsp --vscode`.
'use strict';

const vscode = require('vscode');
const { spawn } = require('child_process');

let server; // the kdeps lsp process
let marks; // the DiagnosticCollection
let nextId = 1;
let told = false;

function send(message) {
  if (!server || !server.stdin.writable) return;
  const body = Buffer.from(JSON.stringify({ jsonrpc: '2.0', ...message }), 'utf8');
  server.stdin.write(`Content-Length: ${body.length}\r\n\r\n`);
  server.stdin.write(body);
}

// ours is true for a file that kdeps can read: YAML, or a YAML template.
function ours(doc) {
  return doc.uri.scheme === 'file' && /\.(ya?ml|j2)$/.test(doc.uri.fsPath);
}

function receive(message) {
  if (message.method !== 'textDocument/publishDiagnostics') return;
  const found = message.params.diagnostics.map((d) => {
    const range = new vscode.Range(
      d.range.start.line, d.range.start.character, d.range.end.line, d.range.end.character);
    const severity = d.severity === 1
      ? vscode.DiagnosticSeverity.Error : vscode.DiagnosticSeverity.Warning;
    const mark = new vscode.Diagnostic(range, d.message, severity);
    mark.source = 'kdeps';
    return mark;
  });
  marks.set(vscode.Uri.parse(message.params.uri), found);
}

function start() {
  const program = vscode.workspace.getConfiguration('kdeps').get('path') || 'kdeps';
  const child = spawn(program, ['lsp'], { stdio: ['pipe', 'pipe', 'ignore'] });
  server = child;
  child.on('error', (err) => {
    if (server === child) server = undefined;
    if (told) return;
    told = true;
    vscode.window.showWarningMessage(
      `kdeps: cannot start "${program} lsp" (${err.message}). Set the path of kdeps in the setting kdeps.path.`);
  });
  child.on('exit', () => {
    if (server === child) server = undefined;
    marks.clear();
  });
  child.stdin.on('error', () => {});
  let buffer = Buffer.alloc(0);
  child.stdout.on('data', (chunk) => {
    buffer = Buffer.concat([buffer, chunk]);
    for (;;) {
      const end = buffer.indexOf('\r\n\r\n');
      if (end < 0) return;
      const length = /Content-Length: *(\d+)/i.exec(buffer.toString('ascii', 0, end));
      if (!length) { buffer = buffer.subarray(end + 4); continue; }
      const from = end + 4;
      const to = from + Number(length[1]);
      if (buffer.length < to) return;
      try { receive(JSON.parse(buffer.toString('utf8', from, to))); } catch (e) { /* not for us */ }
      buffer = buffer.subarray(to);
    }
  });
  send({ id: nextId++, method: 'initialize', params: { processId: process.pid, rootUri: null, capabilities: {} } });
  send({ method: 'initialized', params: {} });
  vscode.workspace.textDocuments.filter(ours).forEach(opened);
}

function opened(doc) {
  send({
    method: 'textDocument/didOpen',
    params: { textDocument: { uri: doc.uri.toString(), languageId: 'yaml', version: doc.version, text: doc.getText() } },
  });
}

function activate(context) {
  marks = vscode.languages.createDiagnosticCollection('kdeps');
  context.subscriptions.push(
    marks,
    vscode.workspace.onDidOpenTextDocument((doc) => { if (ours(doc)) opened(doc); }),
    vscode.workspace.onDidChangeTextDocument((e) => {
      if (!ours(e.document) || e.contentChanges.length === 0) return;
      send({
        method: 'textDocument/didChange',
        params: {
          textDocument: { uri: e.document.uri.toString(), version: e.document.version },
          contentChanges: [{ text: e.document.getText() }],
        },
      });
    }),
    vscode.workspace.onDidSaveTextDocument((doc) => {
      if (ours(doc)) send({ method: 'textDocument/didSave', params: { textDocument: { uri: doc.uri.toString() } } });
    }),
    vscode.workspace.onDidCloseTextDocument((doc) => {
      if (ours(doc)) send({ method: 'textDocument/didClose', params: { textDocument: { uri: doc.uri.toString() } } });
    }),
    vscode.workspace.onDidChangeConfiguration((e) => {
      if (!e.affectsConfiguration('kdeps.path')) return;
      told = false;
      stop();
      start();
    }),
  );
  start();
}

function stop() {
  if (!server) return;
  const child = server;
  send({ id: nextId++, method: 'shutdown' });
  send({ method: 'exit' });
  child.stdin.end();
  server = undefined;
}

function deactivate() {
  stop();
}

module.exports = { activate, deactivate };
