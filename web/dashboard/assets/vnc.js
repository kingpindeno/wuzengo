// VNC WebSocket Client for WUZENGO Dashboard
// Connects to /api/v1/agent/vnc?id={{.DeviceID}} and renders binary frames to <canvas>

class VNCClient {
    constructor(deviceId, canvasId = 'vncCanvas') {
        this.deviceId = deviceId;
        this.canvas = document.getElementById(canvasId);
        this.ctx = this.canvas ? this.canvas.getContext('2d') : null;
        this.ws = null;
        this.quality = 'medium';
        this.scale = 1;
        this.width = 0;
        this.height = 0;
        this.reconnectAttempts = 0;
        this.maxReconnectAttempts = 5;
        this.reconnectDelay = 2000;
        this.framePending = false;
        this.inputHandlersAttached = false;

        if (!this.canvas || !this.ctx) {
            console.error('VNCClient: Canvas element not found:', canvasId);
        }
    }

    connect() {
        if (!this.canvas || !this.ctx) {
            console.error('Cannot connect: canvas not available');
            return Promise.reject(new Error('Canvas not available'));
        }

        const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
        const wsUrl = `${protocol}//${window.location.host}/api/v1/agent/vnc?id=${encodeURIComponent(this.deviceId)}`;

        console.log('[VNCClient] Connecting to:', wsUrl);

        return new Promise((resolve, reject) => {
            try {
                this.ws = new WebSocket(wsUrl);
                this.ws.binaryType = 'arraybuffer';

                this.ws.onopen = () => {
                    console.log('[VNCClient] WebSocket connected');
                    this.reconnectAttempts = 0;
                    this.attachInputHandlers();
                    this.requestFrame();
                    resolve();
                };

                this.ws.onmessage = (event) => {
                    this.handleMessage(event.data);
                };

                this.ws.onerror = (error) => {
                    console.error('[VNCClient] WebSocket error:', error);
                    if (this.reconnectAttempts === 0) {
                        reject(error);
                    }
                };

                this.ws.onclose = (event) => {
                    console.log('[VNCClient] WebSocket closed:', event.code, event.reason);
                    this.detachInputHandlers();
                    this.attemptReconnect();
                };
            } catch (err) {
                console.error('[VNCClient] Failed to create WebSocket:', err);
                reject(err);
            }
        });
    }

    disconnect() {
        this.detachInputHandlers();
        if (this.ws) {
            this.ws.close(1000, 'Client disconnect');
            this.ws = null;
        }
    }

    attemptReconnect() {
        if (this.reconnectAttempts < this.maxReconnectAttempts) {
            this.reconnectAttempts++;
            const delay = this.reconnectDelay * this.reconnectAttempts;
            console.log(`[VNCClient] Reconnecting in ${delay}ms (attempt ${this.reconnectAttempts})`);
            setTimeout(() => this.connect(), delay);
        } else {
            console.error('[VNCClient] Max reconnection attempts reached');
            this.emitEvent('error', { message: 'Connection lost. Max reconnection attempts reached.' });
        }
    }

    handleMessage(data) {
        if (data instanceof ArrayBuffer || data instanceof Blob) {
            // Binary frame data
            const arrayBuffer = data instanceof Blob ? this.readBlobAsArrayBuffer(data) : data;
            if (arrayBuffer instanceof Promise) {
                arrayBuffer.then(buf => this.decodeAndRender(new Uint8Array(buf)));
            } else {
                this.decodeAndRender(new Uint8Array(arrayBuffer));
            }
        } else if (typeof data === 'string') {
            // JSON control message
            try {
                const msg = JSON.parse(data);
                this.handleControlMessage(msg);
            } catch (e) {
                console.error('[VNCClient] Failed to parse control message:', e);
            }
        }
    }

    readBlobAsArrayBuffer(blob) {
        return new Promise((resolve, reject) => {
            const reader = new FileReader();
            reader.onload = () => resolve(reader.result);
            reader.onerror = () => reject(reader.error);
            reader.readAsArrayBuffer(blob);
        });
    }

    handleControlMessage(msg) {
        switch (msg.type) {
            case 'init':
            case 'resize':
                this.width = msg.width;
                this.height = msg.height;
                this.resizeCanvas();
                break;
            case 'quality':
                this.quality = msg.quality;
                break;
            case 'error':
                console.error('[VNCClient] Server error:', msg.message);
                this.emitEvent('error', { message: msg.message });
                break;
            case 'frame_ack':
                this.framePending = false;
                this.requestFrame();
                break;
        }
    }

    decodeAndRender(uint8Array) {
        // Expecting PNG/JPEG binary data
        const blob = new Blob([uint8Array], { type: 'image/png' });
        const url = URL.createObjectURL(blob);

        const img = new Image();
        img.onload = () => {
            this.renderFrame(img);
            URL.revokeObjectURL(url);
            this.framePending = false;
            this.requestFrame();
        };
        img.onerror = () => {
            console.error('[VNCClient] Failed to decode frame');
            URL.revokeObjectURL(url);
            this.framePending = false;
            this.requestFrame();
        };
        img.src = url;
    }

    renderFrame(img) {
        if (!this.ctx || !this.canvas) return;

        const container = this.canvas.parentElement;
        const maxWidth = container ? container.clientWidth - 20 : window.innerWidth * 0.9;
        const maxHeight = container ? container.clientHeight - 20 : window.innerHeight * 0.7;

        const scaleX = maxWidth / img.width;
        const scaleY = maxHeight / img.height;
        this.scale = Math.min(scaleX, scaleY, 1);

        // Set canvas size (CSS pixels)
        this.canvas.width = Math.floor(img.width * this.scale);
        this.canvas.height = Math.floor(img.height * this.scale);

        // Draw frame
        this.ctx.drawImage(img, 0, 0, this.canvas.width, this.canvas.height);
    }

    resizeCanvas() {
        // Canvas will be resized on next frame render based on actual image dimensions
    }

    requestFrame() {
        if (this.framePending) return;
        if (this.ws && this.ws.readyState === WebSocket.OPEN) {
            this.framePending = true;
            this.ws.send(JSON.stringify({
                type: 'request_frame',
                quality: this.quality
            }));
        }
    }

    setQuality(quality) {
        if (['low', 'medium', 'high'].includes(quality)) {
            this.quality = quality;
            if (this.ws && this.ws.readyState === WebSocket.OPEN) {
                this.ws.send(JSON.stringify({
                    type: 'set_quality',
                    quality: quality
                }));
            }
        }
    }

    sendInputEvent(eventType, data) {
        if (this.ws && this.ws.readyState === WebSocket.OPEN) {
            this.ws.send(JSON.stringify({
                type: 'input',
                event: eventType,
                data: data
            }));
        }
    }

    attachInputHandlers() {
        if (this.inputHandlersAttached || !this.canvas) return;

        const handleMouse = (e) => {
            const rect = this.canvas.getBoundingClientRect();
            const scale = this.scale || 1;
            const x = Math.round((e.clientX - rect.left) / scale);
            const y = Math.round((e.clientY - rect.top) / scale);
            this.sendInputEvent(e.type, { x, y, button: e.button });
        };

        const handleWheel = (e) => {
            const rect = this.canvas.getBoundingClientRect();
            const scale = this.scale || 1;
            const x = Math.round((e.clientX - rect.left) / scale);
            const y = Math.round((e.clientY - rect.top) / scale);
            this.sendInputEvent('wheel', { x, y, deltaX: e.deltaX, deltaY: e.deltaY });
            e.preventDefault();
        };

        const handleTouch = (e) => {
            const rect = this.canvas.getBoundingClientRect();
            const scale = this.scale || 1;
            const touch = e.touches[0] || e.changedTouches[0];
            if (!touch) return;

            const x = Math.round((touch.clientX - rect.left) / scale);
            const y = Math.round((touch.clientY - rect.top) / scale);
            this.sendInputEvent(e.type === 'touchstart' ? 'mousedown' :
                                e.type === 'touchend' ? 'mouseup' : 'mousemove',
                                { x, y });
            e.preventDefault();
        };

        this.canvas.addEventListener('mousedown', handleMouse);
        this.canvas.addEventListener('mouseup', handleMouse);
        this.canvas.addEventListener('mousemove', handleMouse);
        this.canvas.addEventListener('wheel', handleWheel, { passive: false });
        this.canvas.addEventListener('touchstart', handleTouch, { passive: false });
        this.canvas.addEventListener('touchend', handleTouch, { passive: false });
        this.canvas.addEventListener('touchmove', handleTouch, { passive: false });

        this.inputHandlersAttached = true;
    }

    detachInputHandlers() {
        // Note: We can't easily remove anonymous handlers, so we rely on canvas replacement
        // or the fact that old canvas will be GC'd. For a more robust solution, store handler refs.
        this.inputHandlersAttached = false;
    }

    // Simple event emitter for UI integration
    emitEvent(type, detail) {
        this.canvas?.dispatchEvent(new CustomEvent('vnc:' + type, { detail }));
    }

    on(event, handler) {
        this.canvas?.addEventListener('vnc:' + event, (e) => handler(e.detail));
    }
}

// Export for module systems
if (typeof module !== 'undefined' && module.exports) {
    module.exports = VNCClient;
}

// Global for browser
if (typeof window !== 'undefined') {
    window.VNCClient = VNCClient;
}