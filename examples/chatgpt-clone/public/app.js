// ChatGPT Clone - JavaScript

const API_URL = '/api/v1/chat';

// State
let messages = [];
let selectedModel;
let chatId = newChatId();
let isLoading = false;
let waitTimer;

// DOM Elements
const chatContainer = document.getElementById('chat-container');
const messagesContainer = document.getElementById('messages');
const welcomeMessage = document.getElementById('welcome-message');
const messageInput = document.getElementById('message-input');
const sendBtn = document.getElementById('send-btn');
const modelSelect = document.getElementById('model-select');
selectedModel = modelSelect.value;  // the option with "selected" in index.html
const currentModelName = document.getElementById('current-model-name');
const messageCount = document.getElementById('message-count');

// The server remembers the messages of one chat id. "New chat" takes a new one.
function newChatId() {
    return Date.now().toString(36) + Math.random().toString(36).slice(2, 10);
}

// The name of a model as the selector shows it
function modelName(id) {
    const option = Array.from(modelSelect.options).find(o => o.value === id);
    return option ? option.textContent : id;
}

function escapeHTML(text) {
    return String(text)
        .replace(/&/g, '&amp;')
        .replace(/</g, '&lt;')
        .replace(/>/g, '&gt;');
}

// Initialize
document.addEventListener('DOMContentLoaded', () => {
    // Load saved state from localStorage
    loadState();
    updateUI();

    // Enable send button when there's input
    messageInput.addEventListener('input', () => {
        sendBtn.disabled = messageInput.value.trim() === '' || isLoading;
    });
});

// Load state from localStorage
function loadState() {
    try {
        const savedMessages = localStorage.getItem('chatMessages');
        const savedModel = localStorage.getItem('selectedModel');

        const savedChatId = localStorage.getItem('chatId');

        // Messages with no chat id come from an older version of this page:
        // the server does not know them.
        if (savedMessages && savedChatId) {
            messages = JSON.parse(savedMessages);
            chatId = savedChatId;
        }
        if (savedModel && Array.from(modelSelect.options).some(o => o.value === savedModel)) {
            selectedModel = savedModel;
            modelSelect.value = selectedModel;
        }
    } catch (e) {
        console.error('Error loading state:', e);
    }
}

// Save state to localStorage
function saveState() {
    try {
        localStorage.setItem('chatMessages', JSON.stringify(messages));
        localStorage.setItem('selectedModel', selectedModel);
        localStorage.setItem('chatId', chatId);
    } catch (e) {
        console.error('Error saving state:', e);
    }
}

// Update UI
function updateUI() {
    // Update model display
    currentModelName.textContent = modelName(selectedModel);
    messageCount.textContent = messages.length;

    // Show/hide welcome message
    if (messages.length === 0) {
        welcomeMessage.style.display = 'block';
        messagesContainer.innerHTML = '';
    } else {
        welcomeMessage.style.display = 'none';
        renderMessages();
    }
}

// Render all messages
function renderMessages() {
    messagesContainer.innerHTML = messages.map((msg, index) => createMessageHTML(msg, index)).join('');
    scrollToBottom();
}

// Create HTML for a message
function createMessageHTML(message, index) {
    const isUser = message.role === 'user';
    const avatarText = isUser ? 'You' : 'AI';
    const formattedContent = formatMessage(message.content);
    const meta = message.model ? `<div class="message-meta">Model: ${escapeHTML(modelName(message.model))}</div>` : '';

    return `
        <div class="message ${message.role}">
            <div class="message-avatar">${avatarText}</div>
            <div class="message-content">
                ${formattedContent}
                ${meta}
            </div>
        </div>
    `;
}

// Format message content (basic markdown-like formatting)
function formatMessage(content) {
    if (!content) return '';

    // Ensure content is a string
    if (typeof content !== 'string') {
        content = JSON.stringify(content);
    }

    // Escape HTML
    let formatted = escapeHTML(content);

    // Code blocks
    formatted = formatted.replace(/```(\w*)\n?([\s\S]*?)```/g, (match, lang, code) => {
        return `<pre><code>${code.trim()}</code></pre>`;
    });

    // Inline code
    formatted = formatted.replace(/`([^`]+)`/g, '<code>$1</code>');

    // Bold
    formatted = formatted.replace(/\*\*([^*]+)\*\*/g, '<strong>$1</strong>');

    // Italic
    formatted = formatted.replace(/\*([^*]+)\*/g, '<em>$1</em>');

    // Line breaks
    formatted = formatted.replace(/\n/g, '<br>');

    // Wrap in paragraphs
    return `<p>${formatted}</p>`;
}

// Read a streamed answer: onText gets the reply so far with each piece. Returns
// the JSON of the whole answer. An answer that is not a stream is that JSON.
async function readAnswer(response, onText) {
    if (!(response.headers.get('Content-Type') || '').startsWith('text/event-stream')) {
        return response.json();
    }
    const reader = response.body.pipeThrough(new TextDecoderStream()).getReader();
    let buffer = '';
    let reply = '';
    for (;;) {
        const { value, done } = await reader.read();
        if (done) throw new Error('The answer stopped before its end.');
        buffer += value;
        const events = buffer.split('\n\n');
        buffer = events.pop(); // the last part is not complete yet
        for (const event of events) {
            const [, name, json] = event.match(/^event: (.*)\ndata: (.*)$/);
            const data = JSON.parse(json);
            if (name === 'done' || name === 'error') return data;
            reply = name === 'restart' ? '' : reply + data.text;
            onText(reply);
        }
    }
}

// Show the reply so far in place of the loading dots
function showPartialReply(text) {
    const content = document.querySelector('#loading-message .message-content');
    if (content && text) {
        content.innerHTML = formatMessage(text);
        scrollToBottom();
    }
}

// Send message
async function sendMessage(event) {
    if (event) event.preventDefault();

    const content = messageInput.value.trim();
    if (!content || isLoading) return;

    // Clear input
    messageInput.value = '';
    messageInput.style.height = 'auto';
    sendBtn.disabled = true;

    // Add user message
    const userMessage = { role: 'user', content };
    messages.push(userMessage);
    updateUI();

    // Show loading
    isLoading = true;
    showLoading();

    try {

        const response = await fetch(API_URL, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
                'Accept': 'text/event-stream'
            },
            body: JSON.stringify({
                message: content,
                model: selectedModel,
                chatId
            })
        });

        const data = await readAnswer(response, showPartialReply);

        hideLoading();

        // API returns {success: true, data: {message: "...", model: "...", query: "..."}}
        if (data.success && data.data && data.data.message) {
            let messageContent = data.data.message;

            // Clean up Llama special tokens if present
            if (typeof messageContent === 'string') {
                messageContent = messageContent.replace(/<\|start_header_id\|>assistant<\|end_header_id\|>\n*/g, '');
            }

            const assistantMessage = {
                role: 'assistant',
                content: messageContent,
                model: data.data.model || selectedModel
            };
            messages.push(assistantMessage);
        } else {
            const errorMessage = {
                role: 'assistant',
                content: data.error?.message || data.data?.message || 'Sorry, I encountered an error. Please try again.',
                model: selectedModel,
                error: true
            };
            messages.push(errorMessage);
        }
    } catch (error) {
        hideLoading();
        console.error('Fetch error:', error);
        console.error('Error name:', error.name);
        console.error('Error message:', error.message);

        let errorContent = 'Unable to connect to the server. Please make sure the kdeps agent is running.';
        if (error.name === 'TypeError' && error.message.includes('Failed to fetch')) {
            errorContent = 'Network error: Could not reach the API server. Check if kdeps is running.';
        } else if (error.name === 'SyntaxError') {
            errorContent = 'Server returned invalid response. The LLM might still be processing.';
        } else {
            errorContent = `Error: ${error.message}`;
        }

        const errorMessage = {
            role: 'assistant',
            content: errorContent,
            model: selectedModel,
            error: true
        };
        messages.push(errorMessage);
    }

    isLoading = false;
    // Text typed while the reply was on its way can go now.
    sendBtn.disabled = messageInput.value.trim() === '';
    saveState();
    updateUI();
}

// Show loading indicator
function showLoading() {
    const loadingHTML = `
        <div class="message assistant" id="loading-message">
            <div class="message-avatar">AI</div>
            <div class="message-content">
                <div class="loading">
                    <div class="loading-dot"></div>
                    <div class="loading-dot"></div>
                    <div class="loading-dot"></div>
                </div>
                <div class="message-meta" id="wait-note"></div>
            </div>
        </div>
    `;
    messagesContainer.insertAdjacentHTML('beforeend', loadingHTML);
    scrollToBottom();

    // Say why it takes long. The note goes away with the first words of the reply.
    const start = Date.now();
    waitTimer = setInterval(() => {
        const seconds = Math.round((Date.now() - start) / 1000);
        const note = document.getElementById('wait-note');
        if (note && seconds >= 3) {
            note.textContent = `${seconds} s. The first message to a model takes longer: the model downloads first ` +
                '(1.1 GB or more). The terminal that runs kdeps shows the progress.';
            if (seconds === 3) scrollToBottom();
        }
    }, 1000);
}

// Hide loading indicator
function hideLoading() {
    clearInterval(waitTimer);
    const loadingMessage = document.getElementById('loading-message');
    if (loadingMessage) {
        loadingMessage.remove();
    }
}

// Send suggestion
function sendSuggestion(text) {
    messageInput.value = text;
    sendBtn.disabled = false;
    sendMessage();
}

// Clear chat
function clearChat() {
    messages = [];
    chatId = newChatId();
    saveState();
    updateUI();
}

// Update model
function updateModel() {
    selectedModel = modelSelect.value;
    currentModelName.textContent = modelName(selectedModel);
    saveState();
}

// Handle keyboard input
function handleKeyDown(event) {
    // Send on Enter (without Shift)
    if (event.key === 'Enter' && !event.shiftKey) {
        event.preventDefault();
        if (!sendBtn.disabled) {
            sendMessage();
        }
    }
}

// Auto-resize textarea
function autoResize(textarea) {
    textarea.style.height = 'auto';
    textarea.style.height = Math.min(textarea.scrollHeight, 200) + 'px';
}

// Scroll to bottom of chat
function scrollToBottom() {
    chatContainer.scrollTop = chatContainer.scrollHeight;
}
