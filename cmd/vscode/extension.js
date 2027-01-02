// Copyright 2026 Kdeps, KvK 94834768. Licensed under the Apache License, Version 2.0.

// The kdeps extension: it starts `kdeps lsp`, sends it the text of each YAML
// file of the editor, and shows the mistakes that it sends back. A typo and a
// line that is missing have a quick fix (the light bulb). On the name of a
// step it goes to the step, lists who names it, says what it does, and it
// completes the name in get('...') and in requires:. It uses no
// package, so that kdeps can write it with no build: see `kdeps lsp --vscode`.
'use strict';

const vscode = require('vscode');
const { spawn } = require('child_process');

let server; // the kdeps lsp process
let marks; // the DiagnosticCollection
let nextId = 1;
let told = false;
const waiting = new Map(); // the requests with no answer yet: id to function

// ask sends a request, and gives its result, or undefined after 5 seconds.
function ask(method, params) {
  return new Promise((resolve) => {
    if (!server || !server.stdin.writable) { resolve(undefined); return; }
    const id = nextId++;
    const timer = setTimeout(() => { waiting.delete(id); resolve(undefined); }, 5000);
    waiting.set(id, (result) => { clearTimeout(timer); resolve(result); });
    send({ id, method, params });
  });
}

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

function toRange(r) {
  return new vscode.Range(r.start.line, r.start.character, r.end.line, r.end.character);
}

// quickFixes asks kdeps for the changes that the marks of these lines propose.
async function quickFixes(doc, range) {
  if (!ours(doc)) return [];
  const found = await ask('textDocument/codeAction', {
    textDocument: { uri: doc.uri.toString() },
    range: { start: { line: range.start.line, character: range.start.character },
      end: { line: range.end.line, character: range.end.character } },
    context: { diagnostics: [] },
  });
  return (found || []).map((a) => {
    const action = new vscode.CodeAction(a.title, vscode.CodeActionKind.QuickFix);
    action.isPreferred = a.isPreferred === true;
    action.edit = new vscode.WorkspaceEdit();
    for (const [uri, edits] of Object.entries(a.edit.changes)) {
      for (const e of edits) action.edit.replace(vscode.Uri.parse(uri), toRange(e.range), e.newText);
    }
    const of = (a.diagnostics || [])[0];
    if (of) {
      action.diagnostics = (marks.get(doc.uri) || []).filter(
        (m) => m.message === of.message && m.range.isEqual(toRange(of.range)));
    }
    return action;
  });
}

// askAt sends a request about the place of the cursor.
function askAt(method, doc, place, more) {
  if (!ours(doc)) return Promise.resolve(undefined);
  return ask(method, {
    textDocument: { uri: doc.uri.toString() },
    position: { line: place.line, character: place.character },
    ...more,
  });
}

function toLocation(l) {
  return new vscode.Location(vscode.Uri.parse(l.uri), toRange(l.range));
}

const steps = {
  async provideDefinition(doc, place) {
    const found = await askAt('textDocument/definition', doc, place);
    return found ? toLocation(found) : undefined;
  },
  async provideReferences(doc, place, context) {
    const found = await askAt('textDocument/references', doc, place, { context });
    return (found || []).map(toLocation);
  },
  async provideHover(doc, place) {
    const found = await askAt('textDocument/hover', doc, place);
    return found ? new vscode.Hover(new vscode.MarkdownString(found.contents.value), toRange(found.range)) : undefined;
  },
  async provideCompletionItems(doc, place) {
    const found = await askAt('textDocument/completion', doc, place);
    return (found || []).map((i) => {
      const item = new vscode.CompletionItem(i.label, vscode.CompletionItemKind.Reference);
      item.detail = i.detail;
      item.documentation = new vscode.MarkdownString(i.documentation.value);
      item.insertText = i.textEdit.newText;
      item.range = toRange(i.textEdit.range);
      return item;
    });
  },
};

function receive(message) {
  if (message.id !== undefined && message.method === undefined) {
    const answer = waiting.get(message.id);
    waiting.delete(message.id);
    if (answer) answer(message.result);
    return;
  }
  if (message.method !== 'textDocument/publishDiagnostics') return;
  const found = message.params.diagnostics.map((d) => {
    const range = toRange(d.range);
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
    vscode.languages.registerCodeActionsProvider(
      { scheme: 'file' }, { provideCodeActions: quickFixes },
      { providedCodeActionKinds: [vscode.CodeActionKind.QuickFix] }),
    vscode.languages.registerDefinitionProvider({ scheme: 'file' }, steps),
    vscode.languages.registerReferenceProvider({ scheme: 'file' }, steps),
    vscode.languages.registerHoverProvider({ scheme: 'file' }, steps),
    vscode.languages.registerCompletionItemProvider({ scheme: 'file' }, steps, "'", '"'),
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
