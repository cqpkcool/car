/**
 * FrameModal - 覆盖显示页面的模态窗体组件
 */
class FrameModal {
    /**
     * 创建一个模态窗体实例
     * @param {Object} options - 配置选项
     * @param {HTMLElement} options.container - 容器元素
     */
    constructor(options) {
        // 确保提供了必要的选项
        if (!options.container) {
            throw new Error('必须提供一个容器元素');
        }

        this.container = options.container;
        this.isOpen = false;
        this.iframe = null;
        this.modal = null;
        this.transitionDuration = 300; // 过渡动画持续时间（毫秒）

        // 绑定方法
        this.open = this.open.bind(this);
        this.openWindow = this.openWindow.bind(this);
        this.close = this.close.bind(this);
        this.handleMessage = this.handleMessage.bind(this);

        // 监听来自iframe的消息
        window.addEventListener('message', this.handleMessage);
    }

    /**
     * 打开模态窗体（带关闭按钮）
     * @param {string} url - 要加载的页面 URL
     */
    openWindow(url) {
        if (this.isOpen) return;

        if (!url) {
            throw new Error('必须提供一个URL');
        }

        // 确保容器的定位
        if (getComputedStyle(this.container).position === 'static') {
            this.container.style.position = 'relative';
        }

        // 创建模态窗体容器
        this.modal = document.createElement('div');
        this.modal.className = 'frame-modal';
        this.modal.style.position = 'absolute';
        this.modal.style.top = '0';
        this.modal.style.left = '0';
        this.modal.style.width = '100%';
        this.modal.style.height = '100%';
        this.modal.style.zIndex = '100';
        this.modal.style.display = 'flex';
        this.modal.style.alignItems = 'center';
        this.modal.style.justifyContent = 'center';
        this.modal.style.boxSizing = 'border-box';
        this.modal.style.opacity = '0'; // 初始透明度为0
        this.modal.style.transition = `opacity ${this.transitionDuration}ms ease`; // 添加过渡效果

        // 添加关闭按钮样式
        const style = document.createElement('style');
        style.textContent = `
        .close-btn {
            font-size: 22px;
            color: #8B0000;
            background: none;
            border: none;
            cursor: pointer;
            transition: all 0.3s ease;
            padding: 0;
            margin: 0;
            line-height: 1;
            position: absolute;
            top: 12px;
            right: 16px;
            z-index: 101;
        }

        .close-btn:hover {
            transform: scale(1.1);
        }
        `;
        document.head.appendChild(style);

        // 创建关闭按钮
        const closeButton = document.createElement('button');
        closeButton.textContent = '×';
        closeButton.className = 'close-btn';
        /* 注释掉原有样式
        closeButton.style.position = 'absolute';
        closeButton.style.top = '5px';
        closeButton.style.right = '5px';
        closeButton.style.backgroundColor = 'rgba(0, 0, 0, 0.2)';
        closeButton.style.border = 'none';
        closeButton.style.color = 'white';
        closeButton.style.fontSize = '20px';
        closeButton.style.cursor = 'pointer';
        closeButton.style.zIndex = '101';
        closeButton.style.width = '25px';
        closeButton.style.height = '25px';
        closeButton.style.borderRadius = '50%';
        closeButton.style.display = 'flex';
        closeButton.style.alignItems = 'center';
        closeButton.style.justifyContent = 'center';
        closeButton.style.padding = '0';
        */
        closeButton.addEventListener('click', this.close);
        this.modal.appendChild(closeButton);

        // 创建iframe
        this.iframe = document.createElement('iframe');
        this.iframe.src = url;
        this.iframe.style.width = '100%';
        this.iframe.style.height = '100%';
        this.iframe.style.border = 'none';
        this.iframe.style.backgroundColor = 'white';
        this.iframe.allow = 'accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture';
        this.iframe.allowFullscreen = true;
        this.modal.appendChild(this.iframe);

        // 添加到容器中
        this.container.appendChild(this.modal);
        this.isOpen = true;

        // 使用 requestAnimationFrame 确保 DOM 已更新后再设置透明度为 1
        requestAnimationFrame(() => {
            this.modal.style.opacity = '1';
        });
    }

    /**
     * 打开模态窗体（不带关闭按钮）
     * @param {string} url - 要加载的页面 URL
     */
    open(url) {
        if (this.isOpen) return;

        if (!url) {
            throw new Error('必须提供一个URL');
        }

        // 确保容器的定位
        if (getComputedStyle(this.container).position === 'static') {
            this.container.style.position = 'relative';
        }

        // 创建模态窗体容器
        this.modal = document.createElement('div');
        this.modal.className = 'frame-modal';
        this.modal.style.position = 'absolute';
        this.modal.style.top = '0';
        this.modal.style.left = '0';
        this.modal.style.width = '100%';
        this.modal.style.height = '100%';
        this.modal.style.zIndex = '100';
        this.modal.style.display = 'flex';
        this.modal.style.alignItems = 'center';
        this.modal.style.justifyContent = 'center';
        this.modal.style.boxSizing = 'border-box';
        this.modal.style.opacity = '0'; // 初始透明度为0
        this.modal.style.transition = `opacity ${this.transitionDuration}ms ease`; // 添加过渡效果

        // 创建iframe（不添加关闭按钮）
        this.iframe = document.createElement('iframe');
        this.iframe.src = url;
        this.iframe.style.width = '100%';
        this.iframe.style.height = '100%';
        this.iframe.style.border = 'none';
        this.iframe.style.backgroundColor = 'white';
        this.iframe.allow = 'accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture';
        this.iframe.allowFullscreen = true;
        this.modal.appendChild(this.iframe);

        // 添加到容器中
        this.container.appendChild(this.modal);
        this.isOpen = true;

        // 使用 requestAnimationFrame 确保 DOM 已更新后再设置透明度为 1
        requestAnimationFrame(() => {
            this.modal.style.opacity = '1';
        });
    }

    openWindowRefresh(url) {
        if (this.isOpen) {
            this.close();
            // 等待关闭动画完成后再打开
            setTimeout(() => {
                this.openWindow(url);
            }, this.transitionDuration);
            return;
        }
        this.openWindow(url);
    }

    openRefresh(url) {
        if (this.isOpen) {
            this.close();
            // 等待关闭动画完成后再打开
            setTimeout(() => {
                this.open(url);
            }, this.transitionDuration);
            return;
        }
        this.open(url);
    }

    /**
     * 关闭模态窗体
     */
    close() {
        if (!this.isOpen || !this.modal) return;

        // 设置透明度为 0 触发淡出效果
        this.modal.style.opacity = '0';

        // 等待淡出动画结束后移除元素
        setTimeout(() => {
            // 移除模态窗体
            if (this.modal && this.container.contains(this.modal)) {
                this.container.removeChild(this.modal);
            }

            this.modal = null;
            this.iframe = null;
            this.isOpen = false;
        }, this.transitionDuration);
    }

    /**
     * 处理来自iframe的消息
     * @param {MessageEvent} event - 消息事件
     */
    handleMessage(event) {
        // 处理来自iframe的关闭请求
        if (event.data && event.data.action === 'closeModal') {
            this.close();
        }
    }

    /**
     * 销毁实例，清理事件监听器
     */
    destroy() {
        window.removeEventListener('message', this.handleMessage);
        this.close();
    }
}

// 如果在浏览器环境中，将 FrameModal 暴露为全局变量
if (typeof window !== 'undefined') {
    window.FrameModal = FrameModal;
}

// 支持模块导出
if (typeof module !== 'undefined' && module.exports) {
    module.exports = FrameModal;
} 