import { useState, useRef, useEffect } from 'react';
import './App.css';

function App() {
  const [messages, setMessages] = useState([]);
  const [input, setInput] = useState('');
  const messagesEndRef = useRef(null);

  const scrollToBottom = () => {
    messagesEndRef.current?.scrollIntoView({ behavior: "smooth" });
  }

  useEffect(() => {
    scrollToBottom();
  }, [messages]);

  const handleSend = async () => {
    if (input.trim() === '') return;

    const userMessage = { sender: 'user', text: input };
    setMessages(prev => [...prev, userMessage, { sender: 'ai', text: '' }]);
    const currentInput = input;
    setInput('');

    try {
      const response = await fetch('/api/v1/chat', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({ query: currentInput }),
      });

      if (!response.body) {
        console.error('No response body');
        return;
      }

      const reader = response.body.pipeThrough(new TextDecoderStream()).getReader();

      while (true) {
        const { value, done } = await reader.read();
        if (done) break;
        
        console.log('Raw SSE data:', JSON.stringify(value));
        
        // Gin SSE format: "event:message\ndata:xxx\n\n"
        const events = value.split('\n\n');
        for (const event of events) {
          const lines = event.trim().split('\n');
          let data = '';
          for (const line of lines) {
            if (line.startsWith('data:')) {
              data = line.substring(5).trim();
              // 处理 JSON 字符串（去除首尾引号）
              if (data.startsWith('"') && data.endsWith('"')) {
                try {
                  data = JSON.parse(data);
                } catch (e) {
                  console.error('JSON parse error:', e);
                }
              }
            }
          }
          if (data) {
            console.log('Extracted data:', JSON.stringify(data));
            setMessages(prev => {
                const lastMessage = prev[prev.length - 1];
                if (lastMessage && lastMessage.sender === 'ai') {
                    const updatedMessage = { ...lastMessage, text: lastMessage.text + data };
                    return [...prev.slice(0, -1), updatedMessage];
                }
                return prev;
            });
          }
        }
      }
    } catch (error) {
      console.error("Fetch stream failed:", error);
      setMessages(prev => {
        const lastMessage = prev[prev.length - 1];
        if (lastMessage.sender === 'ai' && lastMessage.text === '') {
            return [...prev.slice(0, -1), { sender: 'ai', text: 'Error connecting to the server.' }];
        }
        return prev;
      });
    }
  };

  const handleFileUpload = async (event) => {
    const file = event.target.files[0];
    if (!file) return;

    const formData = new FormData();
    formData.append('file', file);

    try {
      const response = await fetch('/api/v1/upload', {
        method: 'POST',
        body: formData,
      });
      const data = await response.json();
      if (response.ok) {
        alert(`File uploaded successfully! Task ID: ${data.task_id}`);
      } else {
        alert(`Upload failed: ${data.error}`);
      }
    } catch (error) {
      console.error('Upload error:', error);
      alert('Upload failed: Could not connect to the server.');
    }
  };

  return (
    <div className="app-container">
      <div className="chat-window">
        <div className="messages-area">
          {messages.map((msg, index) => (
            <div key={index} className={`message ${msg.sender}`}>
              <p>{msg.text}</p>
            </div>
          ))}
          <div ref={messagesEndRef} />
        </div>
        <div className="input-area">
          <input
            type="text"
            value={input}
            onChange={(e) => setInput(e.target.value)}
            onKeyPress={(e) => e.key === 'Enter' && handleSend()}
            placeholder="Type your message..."
          />
          <button onClick={handleSend}>Send</button>
          <label htmlFor="file-upload" className="file-upload-label">
            Upload PDF
          </label>
          <input id="file-upload" type="file" accept=".pdf" onChange={handleFileUpload} style={{ display: 'none' }} />
        </div>
      </div>
    </div>
  );
}

export default App;
