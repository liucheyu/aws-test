const readline = require('node:readline');

//const serverUrl = 'ws://127.0.0.1:8081/ws';
const serverUrl = 'ws://56.155.137.7:8080/ws';
const maxMessageBytes = 1 << 20;

console.log('歡迎使用 WebSocket 回音測試 client！');
console.log(`正在連線至 ${serverUrl} ...`);

if (typeof WebSocket !== 'function') {
  console.error('需要 Node.js 22.4 以上版本的內建 WebSocket。');
  process.exitCode = 1;
} else {
  const socket = new WebSocket(serverUrl);
  let input;
  let pendingResponses = 0;
  let inputEnded = false;
  let stopping = false;

  function closeConnection() {
    if (socket.readyState === WebSocket.CONNECTING || socket.readyState === WebSocket.OPEN) {
      socket.close(1000);
    }
  }

  function stop() {
    stopping = true;
    if (input) input.close();
    closeConnection();
  }

  process.once('SIGINT', stop);

  socket.addEventListener('open', () => {
    console.log('已連線。輸入訊息後按 Enter 送出，按 Ctrl+C 結束。');
    input = readline.createInterface({
      input: process.stdin,
      output: process.stdout,
      terminal: Boolean(process.stdin.isTTY && process.stdout.isTTY),
      prompt: '> ',
    });

    input.on('line', (line) => {
      if (Buffer.byteLength(line, 'utf8') > maxMessageBytes) {
        console.error('訊息超過 1 MiB，未送出。');
      } else {
        try {
          socket.send(line);
          pendingResponses++;
        } catch (error) {
          console.error('傳送失敗：', error.message);
          process.exitCode = 1;
          stop();
          return;
        }
      }
      input.prompt();
    });

    input.on('SIGINT', stop);
    input.on('close', () => {
      inputEnded = true;
      if (!stopping && pendingResponses === 0) closeConnection();
    });
    input.prompt();
  });

  socket.addEventListener('message', (event) => {
    if (input && input.terminal && !inputEnded) {
      readline.clearLine(process.stdout, 0);
      readline.cursorTo(process.stdout, 0);
    }
    console.log('伺服器回應：', event.data);
    if (pendingResponses > 0) pendingResponses--;
    if (inputEnded && pendingResponses === 0) {
      closeConnection();
    } else if (input && !inputEnded) {
      input.prompt(true);
    }
  });

  socket.addEventListener('error', (event) => {
    if (!stopping) {
      console.error('WebSocket 錯誤：', event.error?.message || event.message || '無法連線或連線發生錯誤');
      process.exitCode = 1;
    }
  });

  socket.addEventListener('close', (event) => {
    if (input && !inputEnded) input.close();
    process.removeListener('SIGINT', stop);
    if (!stopping && event.code !== 1000) process.exitCode = 1;
    if (!stopping && pendingResponses > 0) {
      console.error(`連線關閉前仍有 ${pendingResponses} 筆訊息未收到回應。`);
      process.exitCode = 1;
    }
    console.log(`連線已關閉（代碼 ${event.code}${event.reason ? `，原因：${event.reason}` : ''}）。`);
  });
}
