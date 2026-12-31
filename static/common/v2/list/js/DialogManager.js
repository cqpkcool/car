/**
 * 对话框控件
 * 提供各种类型的对话框功能
 */
(function (message) {
    // 添加对话框样式到页面
    function addDialogStyles() {
        const style = document.createElement('style');
        style.textContent = `
            /* 对话框遮罩层 */
            .dlg-dialog-overlay {
                position: fixed;
                top: 0;
                left: 0;
                right: 0;
                bottom: 0;
                background-color: rgba(0, 0, 0, 0.5);
                display: none;
                justify-content: center;
                align-items: center;
                z-index: 2000;
            }

            /* 基础对话框 */
            .dlg-dialog {
                background: var(--white-color, #fff);
                border: 1px solid var(--border-color, #a5b8cf);
                border-radius: 3px;
                width: 400px;
                max-width: 90%;
                position: fixed;
                left: 50%;
                top: 50%;
                transform: translate(-50%, -50%);
                display: none;
                box-shadow: 0 5px 15px rgba(0, 0, 0, 0.3);
                transition: all 0.3s ease;
                z-index: 2001; /* 确保对话框显示在遮罩层之上 */
            }
            
            /* 定位在元素附近的对话框 */
            .dlg-dialog.dlg-dialog-at {
                max-width: 300px;
                transform: none;
                box-shadow: 0 2px 10px rgba(0, 0, 0, 0.2);
                transition: opacity 0.3s ease, transform 0.3s ease;
                animation: dlg-fadein 0.3s;
            }
            
            @keyframes dlg-fadein {
                from { opacity: 0; transform: translateY(10px); }
                to { opacity: 1; transform: translateY(0); }
            }
            
            /* 全屏对话框 */
            .dlg-dialog.dlg-fullscreen {
                width: 100% !important;
                height: 100% !important;
                max-width: 100% !important;
                max-height: 100% !important;
                top: 0 !important;
                left: 0 !important;
                transform: none !important;
                border-radius: 0;
                border: none;
            }
            
            /* 全屏切换按钮 */
            .dlg-dialog-fullscreen-toggle {
                font-size: 16px;
                margin-right: 10px;
                cursor: pointer;
                color: #666;
                background: none;
                border: none;
            }
            
            .dlg-dialog-fullscreen-toggle:hover {
                color: var(--black-color, #000);
            }

            .dlg-dialog-header {
                padding: 10px 15px;
                border-bottom: 1px solid var(--border-color, #a5b8cf);
                background-color: var(--main-bg-color, #e6eef8);
                display: flex;
                align-items: center;
                justify-content: space-between;
                cursor: move;
                user-select: none;
            }
            
            .dlg-dialog-header-buttons {
                display: flex;
                align-items: center;
            }

            .dlg-dialog-title {
                font-size: 16px;
                font-weight: bold;
                margin: 0;
                color: var(--text-color, #333);
            }

            .dlg-dialog-close {
                font-size: 20px;
                font-weight: bold;
                color: #666;
                cursor: pointer;
                background: none;
                border: none;
            }

            .dlg-dialog-close:hover {
                color: var(--black-color, #000);
            }

            .dlg-dialog-body {
                padding: 15px;
                color: var(--text-color, #333);
                line-height: 1.5;
                overflow-y: auto;
                min-height: 150px;
                flex: 1;
            }
            
            .dlg-dialog.dlg-fullscreen .dlg-dialog-body {
                height: calc(100% - 110px);  /* 减去头部和底部的高度 */
                overflow-y: auto;
            }

            .dlg-dialog-footer {
                padding: 10px 15px;
                border-top: 1px solid var(--border-color, #a5b8cf);
                background-color: var(--main-bg-color, #e6eef8);
                display: flex;
                justify-content: flex-end;
                gap: 10px;
            }

            /* 警告对话框 */
            .dlg-dialog-warning .dlg-dialog-header {
                background-color: #fff3e0;
                border-color: #ffcc80;
            }

            /* 错误对话框 */
            .dlg-dialog-error .dlg-dialog-header {
                background-color: #fdeaea;
                border-color: #f5c6cb;
            }

            /* 成功对话框 */
            .dlg-dialog-success .dlg-dialog-header {
                background-color: #e8f5e9;
                border-color: #a5d6a7;
            }

            /* 确认对话框 */
            .dlg-dialog-confirm .dlg-dialog-body {
                display: flex;
                align-items: center;
                gap: 15px;
            }

            .dlg-confirm-icon {
                width: 32px;
                height: 32px;
                background: #fff3e0;
                border-radius: 50%;
                display: flex;
                align-items: center;
                justify-content: center;
                color: #f57c00;
                font-size: 20px;
            }

            /* 表单对话框 */
            .dlg-dialog-form .dlg-form-group {
                margin-bottom: var(--margin-bottom, 3px);
                display: flex;
                align-items: flex-start;
            }
            
            .dlg-dialog-form .dlg-form-row {
                display: flex;
                gap: 15px;
                margin-bottom: var(--margin-bottom, 3px);
            }
            
            .dlg-dialog-form .dlg-form-row .dlg-form-group {
                flex: 1;
                margin-bottom: 0;
            }

            .dlg-form-group label {
                text-align: right;
                padding: 8px 15px 8px 0;
                margin-bottom: 0;
                color: var(--text-color, #333);
                font-size: var(--font-size-small, 12px);
                font-weight: bold;
                white-space: nowrap;
            }

            .dlg-form-group .dlg-input-wrapper {
                flex: 1;
                padding: 0;
            }

            .dlg-form-group input,
            .dlg-form-group select,
            .dlg-form-group textarea {
                width: 100%;
                padding: 5px 8px;
                border: 1px solid var(--border-color, #a5b8cf);
                border-radius: 3px;
                font-size: var(--font-size-medium, 14px);
                min-height: 30px;
            }

            .dlg-form-group input:focus,
            .dlg-form-group select:focus,
            .dlg-form-group textarea:focus {
                border-color: var(--focus-border-color, #3b73b9);
                outline: none;
                box-shadow: var(--focus-shadow, 0 0 3px rgba(59, 115, 185, 0.5));
            }

            /* 加载对话框 */
            .dlg-dialog-loading .dlg-dialog-body {
                display: flex;
                flex-direction: column;
                align-items: center;
                gap: 15px;
            }

            .dlg-loading-spinner {
                width: 40px;
                height: 40px;
                border: 3px solid var(--hover-color, #d0dbe9);
                border-top: 3px solid var(--active-button-bg, #3b73b9);
                border-radius: 50%;
                animation: dlg-spin 1s linear infinite;
            }

            @keyframes dlg-spin {
                0% { transform: rotate(0deg); }
                100% { transform: rotate(360deg); }
            }

            /* 按钮样式 */
            .dlg-dialog .dlg-btn {
                padding: 8px 16px;
                border-radius: 3px;
                cursor: pointer;
                font-size: var(--font-size-medium, 14px);
                border: 1px solid var(--active-button-border, #2a5688);
                transition: all 0.2s;
                background: var(--active-button-bg, #3b73b9);
                color: var(--white-color, #fff);
                height: var(--button-height, 32px);
            }

            .dlg-dialog .dlg-btn:hover {
                background: var(--focus-border-color, #3b73b9);
                box-shadow: var(--focus-shadow, 0 0 3px rgba(59, 115, 185, 0.5));
            }

            .dlg-dialog .dlg-btn-secondary {
                background: var(--main-bg-color, #e6eef8);
                border-color: var(--border-color, #a5b8cf);
                color: var(--text-color, #333);
            }

            .dlg-dialog .dlg-btn-secondary:hover {
                background: var(--hover-color, #d0dbe9);
            }

            .dlg-dialog .dlg-btn-warning {
                background: #f57c00;
                border-color: #e65100;
            }

            .dlg-dialog .dlg-btn-warning:hover {
                background: #ff8f00;
            }

            .dlg-dialog .dlg-btn-error {
                background: #d32f2f;
                border-color: #b71c1c;
            }

            .dlg-dialog .dlg-btn-error:hover {
                background: #e53935;
            }

            .dlg-show {
                display: block !important;
            }
        `;
        document.head.appendChild(style);
    }

    // 创建对话框遮罩层
    function createOverlay() {
        const overlay = document.createElement('div');
        overlay.className = 'dlg-dialog-overlay';
        overlay.id = 'dialog-overlay';
        document.body.appendChild(overlay);

        // 点击遮罩层关闭所有对话框
        overlay.addEventListener('click', function(e) {
            if (e.target === overlay) {
                const dialogs = document.querySelectorAll('.dlg-dialog.dlg-show');
                dialogs.forEach(dialog => {
                    Dialog.hide(dialog.id);
                });
            }
        });

        return overlay;
    }

    // 生成唯一ID
    function generateId(prefix = 'dialog') {
        return `${prefix}-${Date.now()}-${Math.floor(Math.random() * 1000)}`;
    }

    // 拖动对话框实现
    function makeDraggable(dialog) {
        const header = dialog.querySelector('.dlg-dialog-header');
        if (!header) return;

        let isDragging = false;
        let offsetX, offsetY;

        header.addEventListener('mousedown', function(e) {
            isDragging = true;

            const rect = dialog.getBoundingClientRect();
            offsetX = e.clientX - rect.left;
            offsetY = e.clientY - rect.top;

            dialog.style.transition = 'none';
            dialog.style.transform = 'none';
            dialog.style.left = rect.left + 'px';
            dialog.style.top = rect.top + 'px';
        });

        document.addEventListener('mousemove', function(e) {
            if (!isDragging) return;

            dialog.style.left = (e.clientX - offsetX) + 'px';
            dialog.style.top = (e.clientY - offsetY) + 'px';
        });

        document.addEventListener('mouseup', function() {
            isDragging = false;
        });
    }

    // 对话框主对象
    const DialogManager = {

        // 显示对话框
        show: function(dialogId) {
            const dialog = typeof dialogId === 'string' ? document.getElementById(dialogId) : dialogId;
            if (!dialog) return;

            dialog.classList.add('dlg-show');

            // 将当前对话框置顶，确保它显示在其他对话框之上
            const currentMaxZIndex = this._getMaxZIndex();
            dialog.style.zIndex = (currentMaxZIndex + 1).toString();

            return dialog;
        },

        // 获取当前最高的z-index值
        _getMaxZIndex: function() {
            const dialogs = document.querySelectorAll('.dlg-dialog');
            let maxZIndex = 2001; // 基础z-index值

            dialogs.forEach(dialog => {
                const zIndex = parseInt(window.getComputedStyle(dialog).zIndex, 10);
                if (!isNaN(zIndex) && zIndex > maxZIndex) {
                    maxZIndex = zIndex;
                }
            });

            return maxZIndex;
        },

        // 隐藏对话框
        hide: function(dialogId) {
            const dialog = typeof dialogId === 'string' ? document.getElementById(dialogId) : dialogId;
            if (!dialog) return;

            dialog.classList.remove('dlg-show');

            return dialog;
        },

        // 切换全屏显示
        toggleFullscreen: function(dialogId) {
            const dialog = typeof dialogId === 'string' ? document.getElementById(dialogId) : dialogId;
            if (!dialog) return;

            dialog.classList.toggle('dlg-fullscreen');

            // 更新全屏按钮图标
            const toggleBtn = dialog.querySelector('.dlg-dialog-fullscreen-toggle');
            if (toggleBtn) {
                toggleBtn.innerHTML = dialog.classList.contains('dlg-fullscreen') ? '⊞' : '⊡';
                toggleBtn.title = dialog.classList.contains('dlg-fullscreen') ? '退出全屏' : '全屏显示';
            }

            return dialog;
        },

        // 修改对话框尺寸
        resize: function(dialogId, width, height) {
            const dialog = typeof dialogId === 'string' ? document.getElementById(dialogId) : dialogId;
            if (!dialog) return;

            // 如果是全屏状态，不应用尺寸修改
            if (dialog.classList.contains('dlg-fullscreen')) return dialog;

            if (width) dialog.style.width = typeof width === 'number' ? width + 'px' : width;
            if (height) dialog.style.height = typeof height === 'number' ? height + 'px' : height;

            return dialog;
        },

        // 通用对话框创建方法，增加对话框配置选项
        _createDialog: function(type, options = {}) {
            const id = options.id || generateId(type);

            const dialog = document.createElement('div');
            dialog.className = `dlg-dialog ${options.className || ''}`;
            dialog.id = id;

            // 设置对话框尺寸
            if (options.width) {
                dialog.style.width = typeof options.width === 'number' ? options.width + 'px' : options.width;
            }

            if (options.height) {
                dialog.style.height = typeof options.height === 'number' ? options.height + 'px' : options.height;
            }

            return {
                dialog,
                id
            };
        },

        // 修改创建基础对话框方法，添加参数options
        basic: function(title, message, onConfirm, onCancel, options = {}) {
            const { dialog, id } = this._createDialog('basic', options);
            const dialogId = id;

            // 准备全屏按钮HTML - 默认隐藏，只有当明确设置allowFullscreen为true时才显示
            const fullscreenBtn = options.allowFullscreen === true ?
                `<button class="dlg-dialog-fullscreen-toggle" title="全屏显示">⊡</button>` : '';

            dialog.innerHTML = `
                <div class="dlg-dialog-header">
                    <div class="dlg-dialog-title">${title || '提示'}</div>
                    <div class="dlg-dialog-header-buttons">
                        ${fullscreenBtn}
                        <button class="dlg-dialog-close">&times;</button>
                    </div>
                </div>
                <div class="dlg-dialog-body">
                    <p>${message || ''}</p>
                </div>
                <div class="dlg-dialog-footer">
                    <button class="dlg-btn dlg-btn-secondary" id="${dialogId}-cancel">取消</button>
                    <button class="dlg-btn" id="${dialogId}-confirm">确定</button>
                </div>
            `;

            document.body.appendChild(dialog);

            // 绑定事件
            const closeBtn = dialog.querySelector('.dlg-dialog-close');
            const confirmBtn = document.getElementById(`${dialogId}-confirm`);
            const cancelBtn = document.getElementById(`${dialogId}-cancel`);
            const fullscreenToggle = dialog.querySelector('.dlg-dialog-fullscreen-toggle');

            if (fullscreenToggle) {
                fullscreenToggle.addEventListener('click', () => {
                    this.toggleFullscreen(dialogId);
                });
            }

            closeBtn.addEventListener('click', () => {
                this.hide(dialogId);
                if (typeof onCancel === 'function') onCancel();
                setTimeout(() => dialog.remove(), 300);
            });

            confirmBtn.addEventListener('click', () => {
                this.hide(dialogId);
                if (typeof onConfirm === 'function') onConfirm();
                setTimeout(() => dialog.remove(), 300);
            });

            cancelBtn.addEventListener('click', () => {
                this.hide(dialogId);
                if (typeof onCancel === 'function') onCancel();
                setTimeout(() => dialog.remove(), 300);
            });

            // 使对话框可拖动（除非设置为不可拖动）
            if (options.draggable !== false) {
                makeDraggable(dialog);
            }

            // 如果设置了全屏
            if (options.fullscreen) {
                dialog.classList.add('dlg-fullscreen');
                if (fullscreenToggle) {
                    fullscreenToggle.innerHTML = '⊞';
                    fullscreenToggle.title = '退出全屏';
                }
            }

            // 显示对话框
            this.show(dialog);

            return dialog;
        },

        // 创建确认对话框
        confirm: function(title, message, onConfirm, onCancel, options = {}) {
            const { dialog, id } = this._createDialog('confirm', Object.assign({className: 'dlg-dialog-confirm'}, options));
            const dialogId = id;

            // 准备全屏按钮HTML - 默认隐藏，只有当明确设置allowFullscreen为true时才显示
            const fullscreenBtn = options.allowFullscreen === true ?
                `<button class="dlg-dialog-fullscreen-toggle" title="全屏显示">⊡</button>` : '';

            dialog.innerHTML = `
                <div class="dlg-dialog-header">
                    <div class="dlg-dialog-title">${title || '确认操作'}</div>
                    <div class="dlg-dialog-header-buttons">
                        ${fullscreenBtn}
                        <button class="dlg-dialog-close">&times;</button>
                    </div>
                </div>
                <div class="dlg-dialog-body">
                    <div class="dlg-confirm-icon">!</div>
                    <p>${message || '您确定要执行此操作吗？'}</p>
                </div>
                <div class="dlg-dialog-footer">
                    <button class="dlg-btn dlg-btn-secondary" id="${dialogId}-cancel">取消</button>
                    <button class="dlg-btn dlg-btn-warning" id="${dialogId}-confirm">确认</button>
                </div>
            `;

            document.body.appendChild(dialog);

            // 绑定事件
            const closeBtn = dialog.querySelector('.dlg-dialog-close');
            const confirmBtn = document.getElementById(`${dialogId}-confirm`);
            const cancelBtn = document.getElementById(`${dialogId}-cancel`);
            const fullscreenToggle = dialog.querySelector('.dlg-dialog-fullscreen-toggle');

            if (fullscreenToggle) {
                fullscreenToggle.addEventListener('click', () => {
                    this.toggleFullscreen(dialogId);
                });
            }

            closeBtn.addEventListener('click', () => {
                this.hide(dialogId);
                if (typeof onCancel === 'function') onCancel();
                setTimeout(() => dialog.remove(), 300);
            });

            confirmBtn.addEventListener('click', () => {
                this.hide(dialogId);
                if (typeof onConfirm === 'function') onConfirm();
                setTimeout(() => dialog.remove(), 300);
            });

            cancelBtn.addEventListener('click', () => {
                this.hide(dialogId);
                if (typeof onCancel === 'function') onCancel();
                setTimeout(() => dialog.remove(), 300);
            });

            // 使对话框可拖动（除非设置为不可拖动）
            if (options.draggable !== false) {
                makeDraggable(dialog);
            }

            // 如果设置了全屏
            if (options.fullscreen) {
                dialog.classList.add('dlg-fullscreen');
                if (fullscreenToggle) {
                    fullscreenToggle.innerHTML = '⊞';
                    fullscreenToggle.title = '退出全屏';
                }
            }

            // 显示对话框
            this.show(dialog);

            return dialog;
        },

        // 创建错误对话框
        error: function(title, message, onConfirm, options = {}) {
            const { dialog, id } = this._createDialog('error', Object.assign({className: 'dlg-dialog-error'}, options));
            const dialogId = id;

            // 准备全屏按钮HTML - 默认隐藏，只有当明确设置allowFullscreen为true时才显示
            const fullscreenBtn = options.allowFullscreen === true ?
                `<button class="dlg-dialog-fullscreen-toggle" title="全屏显示">⊡</button>` : '';

            dialog.innerHTML = `
                <div class="dlg-dialog-header">
                    <div class="dlg-dialog-title">${title || '错误提示'}</div>
                    <div class="dlg-dialog-header-buttons">
                        ${fullscreenBtn}
                        <button class="dlg-dialog-close">&times;</button>
                    </div>
                </div>
                <div class="dlg-dialog-body">
                    <p>${message || '操作发生错误'}</p>
                </div>
                <div class="dlg-dialog-footer">
                    <button class="dlg-btn dlg-btn-error" id="${dialogId}-confirm">确定</button>
                </div>
            `;

            document.body.appendChild(dialog);

            // 绑定事件
            const closeBtn = dialog.querySelector('.dlg-dialog-close');
            const confirmBtn = document.getElementById(`${dialogId}-confirm`);
            const fullscreenToggle = dialog.querySelector('.dlg-dialog-fullscreen-toggle');

            if (fullscreenToggle) {
                fullscreenToggle.addEventListener('click', () => {
                    this.toggleFullscreen(dialogId);
                });
            }

            closeBtn.addEventListener('click', () => {
                this.hide(dialogId);
                if (typeof onConfirm === 'function') onConfirm();
                setTimeout(() => dialog.remove(), 300);
            });

            confirmBtn.addEventListener('click', () => {
                this.hide(dialogId);
                if (typeof onConfirm === 'function') onConfirm();
                setTimeout(() => dialog.remove(), 300);
            });

            // 使对话框可拖动（除非设置为不可拖动）
            if (options.draggable !== false) {
                makeDraggable(dialog);
            }

            // 如果设置了全屏
            if (options.fullscreen) {
                dialog.classList.add('dlg-fullscreen');
                if (fullscreenToggle) {
                    fullscreenToggle.innerHTML = '⊞';
                    fullscreenToggle.title = '退出全屏';
                }
            }

            // 显示对话框
            this.show(dialog);

            return dialog;
        },

        // 创建加载对话框
        loading: function(title, message, options = {}) {
            const { dialog, id } = this._createDialog('loading', Object.assign({className: 'dlg-dialog-loading'}, options));
            const dialogId = id;

            // 加载对话框默认不显示全屏按钮，除非明确指定
            const fullscreenBtn = options.allowFullscreen === true ?
                `<button class="dlg-dialog-fullscreen-toggle" title="全屏显示">⊡</button>` : '';

            // 加载对话框默认不显示关闭按钮，除非明确指定
            const closeBtn = options.showClose ?
                `<button class="dlg-dialog-close">&times;</button>` : '';

            dialog.innerHTML = `
                <div class="dlg-dialog-header">
                    <div class="dlg-dialog-title">${title || '正在处理'}</div>
                    <div class="dlg-dialog-header-buttons">
                        ${fullscreenBtn}
                        ${closeBtn}
                    </div>
                </div>
                <div class="dlg-dialog-body">
                    <div class="dlg-loading-spinner"></div>
                    <p>${message || '请稍候，正在处理...'}</p>
                </div>
            `;

            document.body.appendChild(dialog);

            // 绑定事件
            const closeBtnElement = dialog.querySelector('.dlg-dialog-close');
            const fullscreenToggle = dialog.querySelector('.dlg-dialog-fullscreen-toggle');

            if (fullscreenToggle) {
                fullscreenToggle.addEventListener('click', () => {
                    this.toggleFullscreen(dialogId);
                });
            }

            if (closeBtnElement) {
                closeBtnElement.addEventListener('click', () => {
                    this.hide(dialogId);
                    if (typeof options.onClose === 'function') options.onClose();
                    setTimeout(() => dialog.remove(), 300);
                });
            }

            // 使对话框可拖动（除非设置为不可拖动）
            if (options.draggable !== false) {
                makeDraggable(dialog);
            }

            // 如果设置了全屏
            if (options.fullscreen) {
                dialog.classList.add('dlg-fullscreen');
                if (fullscreenToggle) {
                    fullscreenToggle.innerHTML = '⊞';
                    fullscreenToggle.title = '退出全屏';
                }
            }

            // 显示对话框
            this.show(dialog);

            return dialog;
        },

        // 修改创建表单对话框方法，添加参数options
        form: function(title, fields, onSubmit, onCancel, options = {}) {
            // 复用之前的ID生成逻辑，确保其他代码的兼容性
            const dialogId = options.id || generateId('form');

            const dialog = document.createElement('div');
            dialog.className = `dlg-dialog dlg-dialog-form ${options.className || ''}`;
            dialog.id = dialogId;

            // 设置对话框尺寸
            if (options.width) {
                dialog.style.width = typeof options.width === 'number' ? options.width + 'px' : options.width;
            }

            if (options.height) {
                dialog.style.height = typeof options.height === 'number' ? options.height + 'px' : options.height;
            }

            // 构建表单HTML
            let formHtml = '';

            fields.forEach(field => {
                if (field.type === 'row') {
                    // 行布局
                    formHtml += '<div class="dlg-form-row">';
                    field.fields.forEach(rowField => {
                        formHtml += createFormField(rowField);
                    });
                    formHtml += '</div>';
                } else {
                    // 单个字段
                    formHtml += createFormField(field);
                }
            });

            function createFormField(field) {
                let html = '<div class="dlg-form-group">';
                html += `<label>${field.label || ''}</label>`;
                html += '<div class="dlg-input-wrapper">';

                const required = field.required ? 'required' : '';
                const placeholder = field.placeholder ? `placeholder="${field.placeholder}"` : '';
                const name = field.name ? `name="${field.name}"` : '';

                if (field.inputType === 'textarea') {
                    const rows = field.rows || 3;
                    html += `<textarea ${name} rows="${rows}" ${placeholder} ${required}></textarea>`;
                } else if (field.inputType === 'select') {
                    html += `<select ${name} ${required}>`;
                    if (field.options && Array.isArray(field.options)) {
                        field.options.forEach(option => {
                            const value = option.value !== undefined ? `value="${option.value}"` : '';
                            html += `<option ${value}>${option.text || option}</option>`;
                        });
                    }
                    html += '</select>';
                } else {
                    const type = field.inputType || 'text';
                    html += `<input type="${type}" ${name} ${placeholder} ${required}>`;
                }

                html += '</div></div>';
                return html;
            }

            // 准备全屏按钮HTML - 默认隐藏，只有当明确设置allowFullscreen为true时才显示
            const fullscreenBtn = options.allowFullscreen === true ?
                `<button class="dlg-dialog-fullscreen-toggle" title="全屏显示">⊡</button>` : '';

            dialog.innerHTML = `
                <div class="dlg-dialog-header">
                    <div class="dlg-dialog-title">${title || '表单'}</div>
                    <div class="dlg-dialog-header-buttons">
                        ${fullscreenBtn}
                        <button class="dlg-dialog-close">&times;</button>
                    </div>
                </div>
                <div class="dlg-dialog-body">
                    <form id="${dialogId}-form">
                        ${formHtml}
                    </form>
                </div>
                <div class="dlg-dialog-footer">
                    <button class="dlg-btn dlg-btn-secondary" id="${dialogId}-cancel">取消</button>
                    <button class="dlg-btn" id="${dialogId}-submit">保存</button>
                </div>
            `;

            document.body.appendChild(dialog);

            // 计算并设置标签的统一宽度
            function setUniformLabelWidth() {
                // 收集所有列的标签
                const columnLabels = []; // 二维数组，每个元素是一列的标签集合

                // 处理表单行（多列）
                const formRows = dialog.querySelectorAll('.dlg-form-row');
                formRows.forEach(row => {
                    const formGroups = row.querySelectorAll('.dlg-form-group');

                    // 遍历该行的每个表单组
                    formGroups.forEach((group, index) => {
                        const label = group.querySelector('label');
                        if (label) {
                            // 确保columnLabels有足够的数组来存储
                            if (!columnLabels[index]) {
                                columnLabels[index] = [];
                            }

                            // 添加标签到对应的列
                            columnLabels[index].push(label);
                        }
                    });
                });

                // 添加单独行的标签到第一列
                const singleGroups = dialog.querySelectorAll('.dlg-dialog-body > form > .dlg-form-group');
                singleGroups.forEach(group => {
                    const label = group.querySelector('label');
                    if (label) {
                        if (!columnLabels[0]) {
                            columnLabels[0] = [];
                        }
                        columnLabels[0].push(label);
                    }
                });

                // 计算每列的最大宽度并应用
                columnLabels.forEach((labels, colIndex) => {
                    if (labels && labels.length > 0) {
                        // 计算该列的最大宽度
                        let maxColumnWidth = 0;
                        labels.forEach(label => {
                            // 临时重置宽度，确保获取的是自然宽度
                            label.style.width = 'auto';
                            const width = label.offsetWidth;
                            if (width > maxColumnWidth) {
                                maxColumnWidth = width;
                            }
                        });

                        // 设置该列所有标签的宽度
                        if (maxColumnWidth > 0) {
                            labels.forEach(label => {
                                label.style.width = maxColumnWidth + 'px';
                            });
                        }
                    }
                });
            }

            // 对话框显示后稍微延迟调用标签宽度统一设置
            setTimeout(setUniformLabelWidth, 10);

            // 绑定事件
            const closeBtn = dialog.querySelector('.dlg-dialog-close');
            const submitBtn = document.getElementById(`${dialogId}-submit`);
            const cancelBtn = document.getElementById(`${dialogId}-cancel`);
            const form = document.getElementById(`${dialogId}-form`);
            const fullscreenToggle = dialog.querySelector('.dlg-dialog-fullscreen-toggle');

            if (fullscreenToggle) {
                fullscreenToggle.addEventListener('click', () => {
                    this.toggleFullscreen(dialogId);
                    // 全屏切换后重新计算标签宽度
                    setTimeout(setUniformLabelWidth, 10);
                });
            }

            closeBtn.addEventListener('click', () => {
                this.hide(dialogId);
                if (typeof onCancel === 'function') onCancel();
                setTimeout(() => dialog.remove(), 300);
            });

            submitBtn.addEventListener('click', () => {
                // 收集表单数据
                const formData = {};
                const formElements = form.elements;

                for (let i = 0; i < formElements.length; i++) {
                    const element = formElements[i];
                    if (element.name) {
                        formData[element.name] = element.value;
                    }
                }

                this.hide(dialogId);
                if (typeof onSubmit === 'function') onSubmit(formData);
                setTimeout(() => dialog.remove(), 300);
            });

            cancelBtn.addEventListener('click', () => {
                this.hide(dialogId);
                if (typeof onCancel === 'function') onCancel();
                setTimeout(() => dialog.remove(), 300);
            });

            // 使对话框可拖动（除非设置为不可拖动）
            if (options.draggable !== false) {
                makeDraggable(dialog);
            }

            // 如果设置了全屏
            if (options.fullscreen) {
                dialog.classList.add('dlg-fullscreen');
                if (fullscreenToggle) {
                    fullscreenToggle.innerHTML = '⊞';
                    fullscreenToggle.title = '退出全屏';
                }
            }

            // 显示对话框
            this.show(dialog);

            return dialog;
        },

        // 创建自定义对话框
        create: function(options = {}) {
            // 从options中获取参数
            const className = options.type ? 'dlg-dialog-' + options.type : '';
            const { dialog, id } = this._createDialog(options.type || 'custom', {
                className: className,
                width: options.width,
                height: options.height,
                id: options.id
            });
            const dialogId = id;

            // 准备全屏按钮HTML - 默认隐藏，只有当明确设置allowFullscreen为true时才显示
            const fullscreenBtn = options.allowFullscreen === true ?
                `<button class="dlg-dialog-fullscreen-toggle" title="全屏显示">⊡</button>` : '';

            // 构建对话框头部
            let headerHtml = `
                <div class="dlg-dialog-header">
                    <div class="dlg-dialog-title">${options.title || ''}</div>
                    <div class="dlg-dialog-header-buttons">
            `;

            // 是否显示全屏按钮
            if (options.allowFullscreen === true) {
                headerHtml += fullscreenBtn;
            }

            // 是否显示关闭按钮
            if (options.showClose !== false) {
                headerHtml += '<button class="dlg-dialog-close">&times;</button>';
            }

            headerHtml += '</div></div>';

            // 构建对话框内容
            let bodyContent = '';
            if (typeof options.content === 'string') {
                bodyContent = options.content;
            } else if (options.content instanceof HTMLElement) {
                // 如果是DOM元素，先创建一个空的body，后面再appendChild
                bodyContent = '';
            }

            // 构建对话框底部按钮
            let footerHtml = '';
            if (options.buttons && options.buttons.length > 0) {
                footerHtml = '<div class="dlg-dialog-footer">';

                options.buttons.forEach((button, index) => {
                    const buttonId = `${dialogId}-btn-${index}`;
                    const className = button.className || 'dlg-btn';
                    footerHtml += `<button id="${buttonId}" class="${className}">${button.text || '按钮'}</button>`;
                });

                footerHtml += '</div>';
            }

            // 组装对话框HTML
            dialog.innerHTML = `
                ${headerHtml}
                <div class="dlg-dialog-body">${bodyContent}</div>
                ${footerHtml}
            `;

            // 如果content是DOM元素，添加到body中
            if (options.content instanceof HTMLElement) {
                dialog.querySelector('.dlg-dialog-body').appendChild(options.content);
            }

            document.body.appendChild(dialog);

            // 绑定关闭按钮事件
            const closeBtn = dialog.querySelector('.dlg-dialog-close');
            if (closeBtn) {
                closeBtn.addEventListener('click', () => {
                    this.hide(dialogId);
                    if (typeof options.onClose === 'function') options.onClose();

                    // 如果设置了自动移除
                    if (options.autoRemove !== false) {
                        setTimeout(() => dialog.remove(), 300);
                    }
                });
            }

            // 绑定全屏切换按钮事件
            const fullscreenToggle = dialog.querySelector('.dlg-dialog-fullscreen-toggle');
            if (fullscreenToggle) {
                fullscreenToggle.addEventListener('click', () => {
                    this.toggleFullscreen(dialogId);
                });
            }

            // 绑定按钮事件
            if (options.buttons && options.buttons.length > 0) {
                options.buttons.forEach((button, index) => {
                    const buttonId = `${dialogId}-btn-${index}`;
                    const buttonElement = document.getElementById(buttonId);

                    if (buttonElement && typeof button.onClick === 'function') {
                        buttonElement.addEventListener('click', () => {
                            button.onClick();

                            // 如果设置了关闭对话框
                            if (button.closeDialog !== false) {
                                this.hide(dialogId);

                                // 如果设置了自动移除
                                if (options.autoRemove !== false) {
                                    setTimeout(() => dialog.remove(), 300);
                                }
                            }
                        });
                    }
                });
            }

            // 使对话框可拖动（除非设置为不可拖动）
            if (options.draggable !== false) {
                makeDraggable(dialog);
            }

            // 如果设置了全屏
            if (options.fullscreen) {
                dialog.classList.add('dlg-fullscreen');
                if (fullscreenToggle) {
                    fullscreenToggle.innerHTML = '⊞';
                    fullscreenToggle.title = '退出全屏';
                }
            }

            // 显示对话框
            this.show(dialog);

            return dialog;
        },
        // 创建确定对话框（只有一个确定按钮）
        msg: function(title, message, onConfirm, options = {}) {
            const { dialog, id } = this._createDialog('alert', Object.assign({className: 'dlg-dialog-alert'}, options));
            const dialogId = id;

            // 准备全屏按钮HTML - 默认隐藏，只有当明确设置allowFullscreen为true时才显示
            const fullscreenBtn = options.allowFullscreen === true ?
                `<button class="dlg-dialog-fullscreen-toggle" title="全屏显示">⊡</button>` : '';

            dialog.innerHTML = `
                <div class="dlg-dialog-header">
                    <div class="dlg-dialog-title">${title || '提示信息'}</div>
                    <div class="dlg-dialog-header-buttons">
                        ${fullscreenBtn}
                        <button class="dlg-dialog-close">&times;</button>
                    </div>
                </div>
                <div class="dlg-dialog-body">
                    <p>${message || '操作已完成'}</p>
                </div>
                <div class="dlg-dialog-footer">
                    <button class="dlg-btn" id="${dialogId}-confirm">确定</button>
                </div>
            `;

            document.body.appendChild(dialog);

            // 绑定事件
            const closeBtn = dialog.querySelector('.dlg-dialog-close');
            const confirmBtn = document.getElementById(`${dialogId}-confirm`);
            const fullscreenToggle = dialog.querySelector('.dlg-dialog-fullscreen-toggle');

            if (fullscreenToggle) {
                fullscreenToggle.addEventListener('click', () => {
                    this.toggleFullscreen(dialogId);
                });
            }

            closeBtn.addEventListener('click', () => {
                this.hide(dialogId);
                if (typeof onConfirm === 'function') onConfirm();
                setTimeout(() => dialog.remove(), 300);
            });

            confirmBtn.addEventListener('click', () => {
                this.hide(dialogId);
                if (typeof onConfirm === 'function') onConfirm();
                setTimeout(() => dialog.remove(), 300);
            });

            // 使对话框可拖动（除非设置为不可拖动）
            if (options.draggable !== false) {
                makeDraggable(dialog);
            }

            // 如果设置了全屏
            if (options.fullscreen) {
                dialog.classList.add('dlg-fullscreen');
                if (fullscreenToggle) {
                    fullscreenToggle.innerHTML = '⊞';
                    fullscreenToggle.title = '退出全屏';
                }
            }

            // 显示对话框
            this.show(dialog);

            return dialog;
        }
        ,
        alert: function(message){
            this.msg("确定", message, function () {
            }, {});
        }
        ,
        /**
         * 在指定元素附近创建弹出式对话框
         * @param {string} message - 消息内容
         * @param {string|HTMLElement} targetElement - 目标元素（元素ID、选择器或DOM元素）
         * @param {function} onConfirm - 确认按钮回调函数
         * @param {object} options - 配置选项
         * @returns {HTMLElement} 对话框元素
         */
        alertAt: function(message, targetElement, onConfirm, options = {}) {
            // 获取目标元素
            let element = null;
            if (typeof targetElement === 'string') {
                // 尝试作为ID查找
                element = document.getElementById(targetElement);
                // 如果找不到，尝试作为选择器查找
                if (!element) {
                    element = document.querySelector(targetElement);
                }
            } else if (targetElement instanceof HTMLElement) {
                element = targetElement;
            }

            if (!element) {
                console.error('目标元素未找到');
                return this.msg("提示", message, onConfirm, options);
            }

            // 创建对话框
            const { dialog, id } = this._createDialog('alert-at', Object.assign({
                className: 'dlg-dialog-alert dlg-dialog-at',
                draggable: true
            }, options));
            const dialogId = id;

            dialog.innerHTML = `
                <div class="dlg-dialog-header">
                    <div class="dlg-dialog-title">${options.title || '提示信息'}</div>
                    <div class="dlg-dialog-header-buttons">
                        <button class="dlg-dialog-close">&times;</button>
                    </div>
                </div>
                <div class="dlg-dialog-body">
                    <p>${message || ''}</p>
                </div>
                <div class="dlg-dialog-footer">
                    <button class="dlg-btn" id="${dialogId}-confirm">确定</button>
                </div>
            `;

            document.body.appendChild(dialog);

            // 绑定事件
            const closeBtn = dialog.querySelector('.dlg-dialog-close');
            const confirmBtn = document.getElementById(`${dialogId}-confirm`);

            closeBtn.addEventListener('click', () => {
                this.hide(dialogId);
                if (typeof onConfirm === 'function') onConfirm();
                setTimeout(() => dialog.remove(), 300);
            });

            confirmBtn.addEventListener('click', () => {
                this.hide(dialogId);
                if (typeof onConfirm === 'function') onConfirm();
                setTimeout(() => dialog.remove(), 300);
            });

            // 使对话框可拖动
            makeDraggable(dialog);

            // 显示对话框
            this.show(dialog);

            // 定位对话框位置
            this._positionDialogAtElement(dialog, element, options.position || 'bottom');

            return dialog;
        },

        /**
         * 在指定元素附近定位对话框
         * @private
         * @param {HTMLElement} dialog - 对话框元素
         * @param {HTMLElement} element - 目标元素
         * @param {string} position - 位置('top', 'right', 'bottom', 'left')
         */
        _positionDialogAtElement: function(dialog, element, position) {
            const elementRect = element.getBoundingClientRect();
            const dialogRect = dialog.getBoundingClientRect();

            // 重置对话框位置样式
            dialog.style.transform = 'none';

            // 计算位置
            let left, top;
            const spacing = 10; // 间距

            switch (position) {
                case 'top':
                    left = elementRect.left + (elementRect.width / 2) - (dialogRect.width / 2);
                    top = elementRect.top - dialogRect.height - spacing;
                    break;
                case 'right':
                    left = elementRect.right + spacing;
                    top = elementRect.top + (elementRect.height / 2) - (dialogRect.height / 2);
                    break;
                case 'left':
                    left = elementRect.left - dialogRect.width - spacing;
                    top = elementRect.top + (elementRect.height / 2) - (dialogRect.height / 2);
                    break;
                case 'bottom':
                default:
                    left = elementRect.left + (elementRect.width / 2) - (dialogRect.width / 2);
                    top = elementRect.bottom + spacing;
                    break;
            }

            // 确保对话框不超出屏幕
            const viewportWidth = window.innerWidth;
            const viewportHeight = window.innerHeight;

            // 水平边界
            if (left < 10) left = 10;
            if (left + dialogRect.width > viewportWidth - 10) {
                left = viewportWidth - dialogRect.width - 10;
            }

            // 垂直边界
            if (top < 10) top = 10;
            if (top + dialogRect.height > viewportHeight - 10) {
                top = viewportHeight - dialogRect.height - 10;
            }

            // 设置位置
            dialog.style.left = left + 'px';
            dialog.style.top = top + 'px';
        }
    };
    // 暴露Dialog对象到全局
    addDialogStyles();
    window.dialog = DialogManager;
})();