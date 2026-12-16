const assert = require('node:assert/strict');
const path = require('node:path');
const { spawn } = require('node:child_process');
const test = require('node:test');

const clientPath = path.join(__dirname, 'client.js');
const mockWebSocket = `
  const scenario = process.argv[2];
  global.WebSocket = class {
    static CONNECTING = 0;
    static OPEN = 1;
    static CLOSED = 3;
    readyState = WebSocket.CONNECTING;
    listeners = {};
    constructor() {
      setImmediate(() => {
        if (scenario === 'connect-error') {
          this.emit('error', { message: 'connection failed' });
          this.readyState = WebSocket.CLOSED;
          this.emit('close', { code: 1006, reason: '' });
        } else {
          this.readyState = WebSocket.OPEN;
          this.emit('open', {});
          if (scenario === 'server-close') {
            setImmediate(() => {
              this.readyState = WebSocket.CLOSED;
              this.emit('close', { code: 1011, reason: 'internal server error' });
            });
          }
        }
      });
    }
    addEventListener(name, callback) { this.listeners[name] = callback; }
    emit(name, event) { this.listeners[name](event); }
    send(message) {
      if (scenario === 'send-error') throw new Error('send failed');
      if (scenario === 'missing-response') {
        setImmediate(() => {
          this.readyState = WebSocket.CLOSED;
          this.emit('close', { code: 1000, reason: '' });
        });
        return;
      }
      const response = { bytes: Buffer.byteLength(message), message: message.length < 100 ? message : 'large' };
      setImmediate(() => this.emit('message', { data: JSON.stringify(response) }));
    }
    close(code) {
      this.readyState = WebSocket.CLOSED;
      setImmediate(() => this.emit('close', { code: code || 1005, reason: '' }));
    }
  };
  require(process.argv[1]);
`;

function runClient(scenario, input = '') {
  return new Promise((resolve, reject) => {
    const child = spawn(process.execPath, ['-e', mockWebSocket, clientPath, scenario], {
      stdio: ['pipe', 'pipe', 'pipe'],
    });
    let stdout = '';
    let stderr = '';
    child.stdout.setEncoding('utf8').on('data', (data) => { stdout += data; });
    child.stderr.setEncoding('utf8').on('data', (data) => { stderr += data; });
    child.on('error', reject);
    child.on('close', (code) => resolve({ code, stdout, stderr }));
    child.stdin.on('error', (error) => {
      if (error.code !== 'EPIPE') reject(error);
    });
    child.stdin.end(input);
  });
}

test('傳送多筆訊息及空字串，輸入結束後仍顯示所有回應', { timeout: 10000 }, async () => {
  const result = await runClient('echo', 'hello\n\n中文\n');
  assert.equal(result.code, 0);
  assert.match(result.stdout, /歡迎使用/);
  assert.match(result.stdout, /"message":"hello"/);
  assert.match(result.stdout, /"message":""/);
  assert.match(result.stdout, /"message":"中文"/);
  assert.match(result.stdout, /連線已關閉（代碼 1000/);
});

test('依 UTF-8 位元組數檢查 1 MiB 上限', { timeout: 10000 }, async () => {
  const result = await runClient('echo', `${'é'.repeat(524288)}\n${'é'.repeat(524289)}\n`);
  assert.equal(result.code, 0);
  assert.match(result.stdout, /"bytes":1048576/);
  assert.match(result.stderr, /訊息超過 1 MiB，未送出/);
  assert.equal((result.stdout.match(/伺服器回應：/g) || []).length, 1);
});

test('連線或傳送失敗時顯示錯誤並回傳非零狀態', { timeout: 10000 }, async () => {
  const connection = await runClient('connect-error');
  assert.equal(connection.code, 1);
  assert.match(connection.stderr, /connection failed/);

  const send = await runClient('send-error', 'hello\n');
  assert.equal(send.code, 1);
  assert.match(send.stderr, /send failed/);
});

test('伺服器異常關閉時顯示代碼及原因', { timeout: 10000 }, async () => {
  const result = await runClient('server-close', 'hello\n');
  assert.equal(result.code, 1);
  assert.match(result.stdout, /代碼 1011，原因：internal server error/);
});

test('連線正常關閉但仍有未收到的回應時顯示錯誤', { timeout: 10000 }, async () => {
  const result = await runClient('missing-response', 'hello\n');
  assert.equal(result.code, 1);
  assert.match(result.stderr, /1 筆訊息未收到回應/);
});
