/**
 * Dialog类 - 通用对话框管理类
 * 提供了创建、显示、隐藏、最大化、最小化等功能
 * 支持多种对话框类型：确认框、选择框、iframe弹窗等
 */
class Dialog {
    constructor() {
        // 判断当前窗口是否在iframe中,如果window不等于window.top说明是在iframe中
        //this.isInIframe = window !== window.top;
        this.isInIframe = false;
        // 对话框z-index起始值，用于生成唯一的对话框索引
        this.dialogIndex = 15000;
        // Map对象，用于存储所有对话框实例及其相关信息
        this.dialogInstances = new Map();
        // 初始化对话框
        this.init();
        // 创建layer对象，提供open和closeAll方法的快捷访问
        this.layer = {
            open: this.open.bind(this),
            closeAll: this.closeAll.bind(this),
            close: this.close.bind(this)
        };
    }

    /**
     * 初始化方法
     * 加载对话框HTML模板并添加到文档中
     */
    init() {
        // 从服务器加载对话框HTML模板
        fetch('/static/common/dialog/dialog.html')
            .then(response => response.text())
            .then(html => {
                const doc = this.isInIframe ? window.top.document : document;
                const tempDiv = document.createElement('div');
                tempDiv.innerHTML = html;

                // 如果在iframe中，需要将样式和对话框添加到父窗口
                if (this.isInIframe) {
                    this.addStyleToParent(tempDiv.querySelector('link'));
                    this.addDialogsToParent(tempDiv.querySelectorAll('.dialog-overlay'));
                } else {
                    // 直接将HTML添加到当前文档
                    try{
                        doc.body.insertAdjacentHTML('beforeend', html);
                    } catch (error) {
                        console.error('添加对话框HTML到文档时发生错误:', error);
                    }
                }
                // 绑定事件处理程序
                this.bindEvents(doc);
            });
    }

    /**
     * 将CSS样式添加到父窗口
     * @param {HTMLLinkElement} cssLink - CSS链接元素
     */
    addStyleToParent(cssLink) {
        if (!cssLink) return;
        const topDoc = window.top.document;
        const topCssLink = topDoc.createElement('link');
        Object.assign(topCssLink, {
            rel: cssLink.rel,
            href: cssLink.href
        });

        // 检查样式是否已存在，避免重复添加
        const cssExists = Array.from(topDoc.querySelectorAll('link'))
            .some(link => link.href === topCssLink.href);

        if (!cssExists) {
            topDoc.head.appendChild(topCssLink);
        }
    }

    /**
     * 将对话框HTML添加到父窗口
     * @param {NodeList} dialogs - 对话框元素列表
     */
    addDialogsToParent(dialogs) {
        const topDoc = window.top.document;
        dialogs.forEach(dialog => {
            // 避免重复添加相同ID的对话框
            if (!topDoc.getElementById(dialog.id)) {
                topDoc.body.appendChild(dialog);
            }
        });
    }

    /**
     * 绑定对话框相关的事件处理程序
     * @param {Document} doc - 目标文档对象
     */
    bindEvents(doc) {
        // 确保事件只绑定一次的辅助函数
        const bindClickOnce = (selector, handler) => {
            doc.querySelectorAll(selector).forEach(el => {
                if (el._hasBindClick) return;
                el._hasBindClick = true;
                el.addEventListener('click', handler);
            });
        };

        // 绑定确认和关闭按钮事件
        bindClickOnce('.dialog-btn, .dialog-close', e => {
            const dialog = e.target.closest('.dialog-overlay');
            const action = e.target.dataset.action;
            this.handleDialogAction(dialog, action);
        });

        // 绑定选项点击事件
        bindClickOnce('.dialog-select-option', e => {
            const options = e.target.closest('.dialog-select-options').querySelectorAll('.dialog-select-option');
            options.forEach(opt => opt.classList.remove('selected'));
            e.target.classList.add('selected');
        });

        // 绑定最小化按钮事件
        bindClickOnce('.dialog-minimize', e => {
            this.toggleMinimize(e.target.closest('.dialog-container'));
        });

        // 绑定最大化按钮事件
        bindClickOnce('.dialog-maximize', e => {
            this.toggleMaximize(e.target.closest('.dialog-container'));
        });

        // 绑定关闭所有对话框按钮事件
        bindClickOnce('.dialog-closeall', () => this.closeAll());
    }

    /**
     * 处理对话框按钮点击事件
     * @param {HTMLElement} dialog - 对话框元素
     * @param {string} action - 按钮动作类型
     */
    handleDialogAction(dialog, action) {
        if (dialog.id === 'selectDialog') {
            // 处理选择对话框的确认操作
            if (action === 'confirm' && dialog._resolve) {
                const selectedOption = dialog.querySelector('.dialog-select-option.selected');
                dialog._resolve(selectedOption?.dataset.value);
            }
        } else if (dialog.id === 'confirmDialog' && dialog._resolve) {
            // 处理确认对话框的操作
            dialog._resolve(action === 'confirm');
        }
        this.hideDialog(dialog);
    }

    /**
     * 切换对话框状态（最大化/最小化）
     * @param {HTMLElement} dialogContainer - 对话框容器元素
     * @param {string} stateClass - 状态类名
     * @param {string} buttonSelector - 按钮选择器
     * @param {Object} icons - 图标配置对象
     */
    toggleDialogState(dialogContainer, stateClass, buttonSelector, icons) {
        // 保存原始尺寸
        if (!dialogContainer._originalSize && !dialogContainer.classList.contains(stateClass)) {
            dialogContainer._originalSize = {
                width: dialogContainer.style.width,
                height: dialogContainer.style.height
            };
        }

        // 处理与其他状态的切换
        const otherState = stateClass === 'dialog-minimized' ? 'dialog-maximized' : 'dialog-minimized';
        if (dialogContainer.classList.contains(otherState)) {
            dialogContainer.classList.remove(otherState);
            if (dialogContainer._originalSize) {
                Object.assign(dialogContainer.style, dialogContainer._originalSize);
            }
        }

        // 切换状态并更新按钮图标
        dialogContainer.classList.toggle(stateClass);
        const btn = dialogContainer.querySelector(buttonSelector);
        if (btn) {
            const isActive = dialogContainer.classList.contains(stateClass);
            btn.innerHTML = isActive ? icons.active : icons.default;
            btn.setAttribute('aria-label', isActive ? '还原' : icons.label);
        }
    }

    /**
     * 切换对话框最小化状态
     * @param {HTMLElement} dialogContainer - 对话框容器元素
     */
    toggleMinimize(dialogContainer) {
        this.toggleDialogState(dialogContainer, 'dialog-minimized', '.dialog-minimize', {
            active: '□',
            default: '－',
            label: '最小化'
        });
    }

    /**
     * 切换对话框最大化状态
     * @param {HTMLElement} dialogContainer - 对话框容器元素
     */
    toggleMaximize(dialogContainer) {
        this.toggleDialogState(dialogContainer, 'dialog-maximized', '.dialog-maximize', {
            active: '❐',
            default: '□',
            label: '最大化'
        });
    }

    /**
     * 获取当前文档对象
     * @returns {Document} 文档对象
     */
    getDocument() {
        return this.isInIframe ? window.top.document : document;
    }

    /**
     * 显示指定ID的对话框
     * @param {string} dialogId - 对话框ID
     * @returns {HTMLElement|null} 对话框元素或null
     */
    showDialog(dialogId) {
        const dialog = this.getDocument().getElementById(dialogId);
        if (!dialog) return null;

        // 显示对话框并居中定位
        dialog.style.display = 'block';
        const dialogContainer = dialog.querySelector('.dialog-container');
        if (dialogContainer) {
            Object.assign(dialogContainer.style, {
                left: '50%',
                top: '50%',
                transform: 'translate(-50%, -50%)'
            });
        }
        return dialog;
    }

    /**
     * 隐藏对话框
     * @param {HTMLElement} dialog - 对话框元素
     */
    hideDialog(dialog) {
        dialog.style.display = 'none';
        // 如果存在reject回调，则调用
        if (dialog._reject) {
            dialog._reject('dialog_closed');
        }
        // 清理Promise相关的属性
        delete dialog._resolve;
        delete dialog._reject;
    }

    /**
     * 关闭指定索引的对话框
     * @param {number} index - 对话框索引
     */
    close(index) {
        const dialogId = `layerDialog_${index}`;
        const dialog = this.getDocument().getElementById(dialogId);
        if (dialog) {
            this.hideDialog(dialog);
            dialog.remove();
            this.dialogInstances.delete(index);
        }
    }

    /**
     * 显示错误提示对话框
     * @param {string} message - 错误信息
     */
    error(message) {
        const content = this.showDialog('errorDialog')?.querySelector('.dialog-content');
        if (content) {
            this.setStyle(content);
            content.textContent = message;
        }
    }

    setStyle(content) {
        content.style.paddingTop = '10px';
        content.style.paddingRight = '20px';
        content.style.paddingBottom = '15px';
        content.style.paddingLeft = '20px';
        content.style.setProperty('min-height', '100px', 'important');
    }

    /**
     * 显示成功提示对话框
     * @param {string} message - 成功信息
     */
    success(message) {
        const content = this.showDialog('successDialog')?.querySelector('.dialog-content');
        if (content) {
            this.setStyle(content);
            content.textContent = message;
        }
    }

    /**
     * 显示确认对话框
     * @param {string} message - 确认信息
     * @returns {Promise} 返回用户选择结果的Promise
     */
    confirm(message) {
        return this.createPromiseDialog('confirmDialog', message);
    }

    /**
     * 显示选择对话框
     * @param {string} message - 提示信息
     * @param {Array} options - 选项数组
     * @returns {Promise} 返回用户选择结果的Promise
     */
    select(message, options) {
        return this.createPromiseDialog('selectDialog', message, dialog => {
            const optionsContainer = dialog.querySelector('.dialog-select-options');
            optionsContainer.innerHTML = options.map(option => `
                <div class="dialog-select-option" data-value="${option.value}">
                    ${option.label}
                </div>
            `).join('');
        });
    }

    /**
     * 打开新的对话框
     * @param {Object} options - 对话框配置选项
     * @returns {number} 对话框索引
     */
    open(options) {
        const index = this.dialogIndex++;
        const dialogId = `layerDialog_${index}`;
        const dialog = document.createElement('div');
        dialog.id = dialogId;
        dialog.className = 'dialog-overlay';

        // 处理iframe类型的对话框
        if (options.type === 2) {
            const showTitle = options.title !== false;
            const headerContent = showTitle ? `
                <div class="dialog-header">
                    <h3 class="dialog-title">${options.title || ''}</h3>
                    <div class="dialog-header-buttons">
                        <button class="dialog-minimize" aria-label="最小化" title="最小化">－</button>
                        <button class="dialog-maximize" aria-label="最大化" title="最大化">□</button>
                        <button class="dialog-closeall" aria-label="关闭所有" title="关闭所有">✖</button>
                        <button class="dialog-close" aria-label="关闭" title="关闭">&times;</button>
                    </div>
                </div>
            ` : '';

            dialog.innerHTML = `
                <div class="dialog-container${showTitle ? '' : ' dialog-no-title'}" 
                     style="width:${options.area[0]};height:${options.area[1]}">
                    ${headerContent}
                    <div class="dialog-content" 
                         style="height:${showTitle ? 'calc(100% - 50px)' : '100%'};padding:0;">
                        <iframe src="${options.content}" 
                                frameborder="0" 
                                style="width:100%;height:100%;" 
                                data-dialog-index="${index}">
                        </iframe>
                    </div>
                </div>
            `;
        }

        const doc = this.getDocument();
        doc.body.appendChild(dialog);
        dialog.style.display = 'block';

        // 居中定位对话框
        const dialogContainer = dialog.querySelector('.dialog-container');
        if (dialogContainer) {
            Object.assign(dialogContainer.style, {
                left: '50%',
                top: '50%',
                transform: 'translate(-50%, -50%)'
            });
        }

        // 保存对话框实例信息
        this.dialogInstances.set(index, {
            id: dialogId,
            element: dialog,
            options,
            container: dialogContainer,
            originalSize: null,
            state: {
                isMinimized: false,
                isMaximized: false
            }
        });

        this.bindEvents(dialog);
        return index;
    }

    /**
     * 关闭所有对话框
     */
    closeAll() {
        // 使用dialogInstances来关闭对话框
        this.dialogInstances.forEach((instance, index) => {
            const dialog = instance.element;
            if (dialog) {
                this.hideDialog(dialog);
                dialog.remove();
            }
        });

        // 清空dialogInstances并重置索引
        this.dialogInstances.clear();
        this.dialogIndex = 15000;
    }

    /**
     * 关闭最后打开的对话框
     * @returns {boolean} 是否成功关闭对话框
     */
    closeLastDialog() {
        // 获取所有对话框索引并找出最大值
        const indices = Array.from(this.dialogInstances.keys());
        if (indices.length === 0) {
            return false;
        }

        const maxIndex = Math.max(...indices);
        const instance = this.dialogInstances.get(maxIndex);

        if (instance && instance.element) {
            // 关闭对话框
            this.hideDialog(instance.element);
            instance.element.remove();
            this.dialogInstances.delete(maxIndex);
            return true;
        }

        return false;
    }

    /**
     * 创建基于Promise的对话框
     * @param {string} dialogId - 对话框ID
     * @param {string} message - 显示信息
     * @param {Function} contentSetup - 内容设置回调函数
     * @returns {Promise} 返回用户操作结果的Promise
     */
    createPromiseDialog(dialogId, message, contentSetup) {
        return new Promise((resolve, reject) => {
            const dialog = this.showDialog(dialogId);
            if (!dialog) {
                reject('dialog_not_found');
                return;
            }
            dialog.querySelector('.dialog-content').textContent = message;
            this.setStyle(dialog.querySelector('.dialog-content'));
            if (contentSetup) {
                contentSetup(dialog);
            }
            dialog._resolve = resolve;
            dialog._reject = reject;
        });
    }

    /**
     * 显示loading对话框
     * @param {string} message - 加载提示文本
     * @returns {number} loading对话框的索引
     */
    loading(message = '加载中...') {
        const dialog = this.showDialog('loadingDialog');
        if (!dialog) return -1;

        // 设置loading文本
        const loadingText = dialog.querySelector('.loading-text');
        if (loadingText) {
            loadingText.textContent = message;
        }

        // 生成唯一索引
        const index = this.dialogIndex++;
        const dialogId = `layerDialog_${index}`;
        dialog.id = dialogId;

        // 保存对话框实例信息
        this.dialogInstances.set(index, {
            id: dialogId,
            element: dialog,
            options: { type: 'loading' },
            container: dialog.querySelector('.dialog-container')
        });

        return index;
    }

    /**
     * 关闭loading对话框
     * @param {number} index - loading对话框的索引，如果不传则关闭所有loading对话框
     */
    closeLoading(index) {
        if (typeof index === 'number') {
            // 关闭指定索引的loading对话框
            this.close(index);
        } else {
            // 关闭所有loading对话框
            this.dialogInstances.forEach((instance, idx) => {
                if (instance.options.type === 'loading') {
                    this.close(idx);
                }
            });
        }
    }
}

// 创建全局dialog实例
window.dialog = new Dialog();
