// 引入dialog.js
// const script = document.createElement('script');
// script.src = '/static/common/dialog/js/dialog.js';
// document.head.appendChild(script);
// window.dialog = new Dialog();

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
        this.dialogIndex = 1000;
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
                    try {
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
     * @param {string} message - 确认提示信息
     * @param {Function} [onConfirm] - 确认回调函数
     * @param {Function} [onCancel] - 取消回调函数
     * @returns {Promise|undefined} 如果提供了回调函数则无返回值，否则返回Promise
     */
    confirm(message, onConfirm, onCancel) {
        // 如果提供了回调函数，使用回调模式
        if (typeof onConfirm === 'function') {
            const dialog = this.showDialog('confirmDialog');
            if (!dialog) {
                console.error('confirmDialog not found');
                return;
            }
            
            dialog.querySelector('.dialog-content').textContent = message;
            this.setStyle(dialog.querySelector('.dialog-content'));
            
            // 设置回调函数
            dialog._onConfirm = onConfirm;
            dialog._onCancel = onCancel;
            
            // 重写resolve方法以使用回调
            dialog._resolve = (result) => {
                if (result && dialog._onConfirm) {
                    dialog._onConfirm();
                } else if (!result && dialog._onCancel) {
                    dialog._onCancel();
                }
            };
            
            // 清除reject方法
            dialog._reject = null;
            
            return;
        }
        
        // 否则使用Promise模式（保持向后兼容）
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
        this.dialogIndex = 1000;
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

/**
 * 日期时间工具类
 */

// 格式化日期时间
function formatDateTime(datetime) {
    if (!datetime) return '';
    const date = new Date(datetime);
    return `${date.getFullYear()}-${padZero(date.getMonth() + 1)}-${padZero(date.getDate())} ${padZero(date.getHours())}:${padZero(date.getMinutes())}:${padZero(date.getSeconds())}`;
}

// 格式化日期
function formatDate(dateString) {
    const date = new Date(dateString);
    const year = date.getFullYear();
    const month = String(date.getMonth() + 1).padStart(2, '0');
    const day = String(date.getDate()).padStart(2, '0');
    const hours = String(date.getHours()).padStart(2, '0');
    const minutes = String(date.getMinutes()).padStart(2, '0');
    const seconds = String(date.getSeconds()).padStart(2, '0');
    
    return `${year}-${month}-${day} ${hours}:${minutes}:${seconds}`;
}

// 补零
function padZero(num) {
    return num < 10 ? `0${num}` : num;
}

/**
 * 页面管理器类
 * 用于管理content-area中页面的打开、关闭和刷新操作
 */
class PageManager {
    constructor() {
        // 当前页面信息
        this.currentPage = null;
        // 页面序号计数器
        this.pageCounter = 0;
    }

    /**
     * 打开新页面
     * @param {string} url - 页面URL
     * @param {string} title - 页面标题
     * @param {Object} params - 额外参数
     * @returns {boolean} - 是否成功打开
     */
    openPage(url, title, params = {}) {
        try {
            const contentFrame = document.getElementById('content-area');
            if (!contentFrame) return false;

            // 更新页面序号
            this.pageCounter++;

            // 更新当前页面信息
            this.currentPage = {
                url: url,
                title: title,
                params: params,
                timestamp: new Date().getTime(),
                pageNumber: this.pageCounter
            };

            // 加载页面
            contentFrame.src = url;

            // 触发页面打开事件
            const event = new CustomEvent('pageOpened', { detail: this.currentPage });
            document.dispatchEvent(event);

            return true;
        } catch (error) {
            console.error('打开页面失败:', error);
            return false;
        }
    }

    openPage(contentFrame, url, title, params = {}) {
        try {
            if (!contentFrame) return false;

            // 更新页面序号
            this.pageCounter++;

            // 更新当前页面信息
            this.currentPage = {
                url: url,
                title: title,
                params: params,
                timestamp: new Date().getTime(),
                pageNumber: this.pageCounter
            };

            // 加载页面
            contentFrame.src = url;

            // 触发页面打开事件
            const event = new CustomEvent('pageOpened', { detail: this.currentPage });
            document.dispatchEvent(event);

            return true;
        } catch (error) {
            console.error('打开页面失败:', error);
            return false;
        }
    }

    /**
     * 关闭当前页面
     * @returns {boolean} - 是否成功关闭
     */
    closePage() {
        try {
            const contentFrame = document.getElementById('content-area');
            if (!contentFrame) return false;

            // 如果iframe中有dialog对象，先尝试关闭dialog
            if (contentFrame.contentWindow && contentFrame.contentWindow.dialog) {
                if (contentFrame.contentWindow.dialog.closeLastDialog()) {
                    return true;
                }
            }

            // 清空当前页面
            this.currentPage = null;
            contentFrame.src = 'about:blank';
            // 重置页面标题为"首页"
            const pageTitle = document.querySelector('.page-title');
            if (pageTitle) pageTitle.textContent = '首页';

            // 触发页面关闭事件
            const event = new CustomEvent('pageClosed');
            document.dispatchEvent(event);

            return true;
        } catch (error) {
            console.error('关闭页面失败:', error);
            return false;
        }
    }

    /**
     * 刷新当前页面
     * @returns {boolean} - 是否成功刷新
     */
    refreshPage() {
        try {
            const contentFrame = document.getElementById('content-area');
            if (!contentFrame || !this.currentPage) return false;
            //contentFrame.src = this.currentPage.url;
            // 在子页面中监听刷新事件
            // 子页面中添加以下代码:
            // document.addEventListener('pageRefreshed', function(event) {
            //     // 获取传递的页面信息
            //     const pageInfo = event.detail;
            //     // 执行刷新逻辑,如重新加载数据等
            //     loadParamList();
            // });
            const childEvent = new CustomEvent('pageRefreshed', { detail: this.currentPage });
            contentFrame.contentWindow.document.dispatchEvent(childEvent);
            // 触发页面刷新事件
            // const event = new CustomEvent('pageRefreshed', { detail: this.currentPage });
            // document.dispatchEvent(event);
            return true;
        } catch (error) {
            console.error('刷新页面失败:', error);
            return false;
        }
    }

    doSearch() {
        try {
            const contentFrame = document.getElementById('content-area');
            if (!contentFrame || !this.currentPage) return false;
            //contentFrame.src = this.currentPage.url;
            // 在子页面中监听刷新事件
            // 子页面中添加以下代码:
            // document.addEventListener('pageRefreshed', function(event) {
            //     // 获取传递的页面信息
            //     const pageInfo = event.detail;
            //     // 执行刷新逻辑,如重新加载数据等
            //     loadParamList();
            // });
            const childEvent = new CustomEvent('doSearch', { detail: this.currentPage });
            contentFrame.contentWindow.document.dispatchEvent(childEvent);
            // 触发页面刷新事件
            // const event = new CustomEvent('pageRefreshed', { detail: this.currentPage });
            // document.dispatchEvent(event);
            return true;
        } catch (error) {
            console.error('刷新页面失败:', error);
            return false;
        }
    }

    /**
     * 获取当前页面信息
     * @returns {Object|null} - 当前页面信息
     */
    getCurrentPage() {
        return this.currentPage;
    }

    /**
     * 获取当前页面序号
     * @returns {number} - 当前页面序号
     */
    getCurrentPageNumber() {
        return this.currentPage ? this.currentPage.pageNumber : 0;
    }
}
// 导出全局变量和类
// 将页面管理器实例挂载到window对象上,使其可以在全局范围内访问
// 这样其他JS文件可以直接使用pageManager来管理页面
// 将页面管理器实例挂载到window对象上,使其可以在全局范围内访问
// 注意:由于同源策略限制,iframe中的页面只有在同源(相同协议、域名和端口)的情况下才能访问父窗口的pageManager
window.pageManager = new PageManager();

// 为了让iframe中的页面也能访问pageManager,可以通过parent.pageManager来访问
// 示例:在iframe页面中可以这样使用:
// parent.pageManager.refreshPage();
// 将PageManager类也挂载到window对象上
// 这样其他地方如果需要创建新的页面管理器实例,可以通过window.PageManager来访问这个类
//window.PageManager = PageManager;
/**
 * 获取父窗口的页面管理器实例
 * @returns {PageManager} 父窗口的页面管理器实例
 */
function getParentPageManager() {
    return window.top.pageManager;
}

async function post(url, paramData, onSuccess, onFail, onComplete) {
    try {
        const response = await fetch(url, {
            method: 'POST',
            headers: {'Content-Type': 'application/json;charset=UTF-8'},
            body: JSON.stringify(paramData)
        });
        
        // 检查认证状态
        if (response.status === 401) {
            // 清除本地token
            localStorage.removeItem('token');
            // 通知父页面跳转到登录页
            if (window.parent !== window) {
                window.parent.postMessage({
                    type: 'AUTH_EXPIRED',
                    message: '登录已过期，请重新登录'
                }, '*');
            } else {
                window.location.href = '/login';
            }
            return;
        }
        
        const data = await response.json();
        if (data.code === 0) {
            if (onSuccess) onSuccess(data); // 成功回调
        } else {
            if (onFail) {
                onFail(data.message);
            } else {
                dialog.error(data.message);
            }
        }
    } catch (error) {
        if (onFail) {
            onFail(error);
        } else {
            dialog.error(error);
        }
    } finally {
        if (onComplete) onComplete();
    }
}

async function get(url, onSuccess, onFail, onComplete) {
    try {
        const response = await fetch(url, {
            method: 'GET',
            headers: { 'Content-Type': 'application/json;charset=UTF-8' }
        });
        
        // 检查认证状态
        if (response.status === 401) {
            // 清除本地token
            localStorage.removeItem('token');
            // 通知父页面跳转到登录页
            if (window.parent !== window) {
                window.parent.postMessage({
                    type: 'AUTH_EXPIRED',
                    message: '登录已过期，请重新登录'
                }, '*');
            } else {
                window.location.href = '/login';
            }
            return;
        }
        
        const data = await response.json();
        if (data.code === 0) {
            if (onSuccess) onSuccess(data); // 成功回调
        } else {
            if (onFail) {
                onFail(data.message);
            } else {
                dialog.error(data.message);
            }
        }
    } catch (error) {
        if (onFail) {
            onFail(error);
        } else {
            dialog.error(error);
        }
    } finally {
        if (onComplete) onComplete();
    }
}

// PUT 请求方法
async function put(url, paramData, onSuccess, onFail, onComplete) {
    try {
        const response = await fetch(url, {
            method: 'PUT',
            headers: {'Content-Type': 'application/json;charset=UTF-8'},
            body: JSON.stringify(paramData)
        });
        
        // 检查认证状态
        if (response.status === 401) {
            localStorage.removeItem('token');
            if (window.parent !== window) {
                window.parent.postMessage({
                    type: 'AUTH_EXPIRED',
                    message: '登录已过期，请重新登录'
                }, '*');
            } else {
                window.location.href = '/login';
            }
            return;
        }
        
        const data = await response.json();
        if (data.code === 0) {
            if (onSuccess) onSuccess(data);
        } else {
            if (onFail) {
                onFail(data.message);
            } else {
                dialog.error(data.message);
            }
        }
    } catch (error) {
        if (onFail) {
            onFail(error);
        } else {
            dialog.error(error);
        }
    } finally {
        if (onComplete) onComplete();
    }
}

// DELETE 请求方法
async function del(url, onSuccess, onFail, onComplete) {
    try {
        const response = await fetch(url, {
            method: 'DELETE',
            headers: { 'Content-Type': 'application/json;charset=UTF-8' }
        });
        
        // 检查认证状态
        if (response.status === 401) {
            localStorage.removeItem('token');
            if (window.parent !== window) {
                window.parent.postMessage({
                    type: 'AUTH_EXPIRED',
                    message: '登录已过期，请重新登录'
                }, '*');
            } else {
                window.location.href = '/login';
            }
            return;
        }
        
        const data = await response.json();
        if (data.code === 0) {
            if (onSuccess) onSuccess(data);
        } else {
            if (onFail) {
                onFail(data.message);
            } else {
                dialog.error(data.message);
            }
        }
    } catch (error) {
        if (onFail) {
            onFail(error);
        } else {
            dialog.error(error);
        }
    } finally {
        if (onComplete) onComplete();
    }
}

// DELETE 请求方法（带请求体）
async function deleteWithBody(url, paramData, onSuccess, onFail, onComplete) {
    try {
        const response = await fetch(url, {
            method: 'DELETE',
            headers: {'Content-Type': 'application/json;charset=UTF-8'},
            body: JSON.stringify(paramData)
        });
        
        // 检查认证状态
        if (response.status === 401) {
            localStorage.removeItem('token');
            if (window.parent !== window) {
                window.parent.postMessage({
                    type: 'AUTH_EXPIRED',
                    message: '登录已过期，请重新登录'
                }, '*');
            } else {
                window.location.href = '/login';
            }
            return;
        }
        
        const data = await response.json();
        if (data.code === 0) {
            if (onSuccess) onSuccess(data);
        } else {
            if (onFail) {
                onFail(data.message);
            } else {
                dialog.error(data.message);
            }
        }
    } catch (error) {
        if (onFail) {
            onFail(error);
        } else {
            dialog.error(error);
        }
    } finally {
        if (onComplete) onComplete();
    }
}

// PATCH 请求方法
async function patch(url, paramData, onSuccess, onFail, onComplete) {
    try {
        const response = await fetch(url, {
            method: 'PATCH',
            headers: {'Content-Type': 'application/json;charset=UTF-8'},
            body: JSON.stringify(paramData)
        });
        
        // 检查认证状态
        if (response.status === 401) {
            localStorage.removeItem('token');
            if (window.parent !== window) {
                window.parent.postMessage({
                    type: 'AUTH_EXPIRED',
                    message: '登录已过期，请重新登录'
                }, '*');
            } else {
                window.location.href = '/login';
            }
            return;
        }
        
        const data = await response.json();
        if (data.code === 0) {
            if (onSuccess) onSuccess(data);
        } else {
            if (onFail) {
                onFail(data.message);
            } else {
                dialog.error(data.message);
            }
        }
    } catch (error) {
        if (onFail) {
            onFail(error);
        } else {
            dialog.error(error);
        }
    } finally {
        if (onComplete) onComplete();
    }
}

// 文件上传方法
async function uploadFile(url, formData, onSuccess, onFail, onComplete) {
    try {
        const response = await fetch(url, {
            method: 'POST',
            body: formData
        });
        
        // 检查认证状态
        if (response.status === 401) {
            localStorage.removeItem('token');
            if (window.parent !== window) {
                window.parent.postMessage({
                    type: 'AUTH_EXPIRED',
                    message: '登录已过期，请重新登录'
                }, '*');
            } else {
                window.location.href = '/login';
            }
            return;
        }
        
        const data = await response.json();
        if (data.code === 0) {
            if (onSuccess) onSuccess(data);
        } else {
            if (onFail) {
                onFail(data.message);
            } else {
                dialog.error(data.message);
            }
        }
    } catch (error) {
        if (onFail) {
            onFail(error);
        } else {
            dialog.error(error);
        }
    } finally {
        if (onComplete) onComplete();
    }
}

// 文件下载方法
async function downloadFile(url, filename, onSuccess, onFail, onComplete) {
    try {
        const response = await fetch(url, {
            method: 'GET'
        });
        
        // 检查认证状态
        if (response.status === 401) {
            localStorage.removeItem('token');
            if (window.parent !== window) {
                window.parent.postMessage({
                    type: 'AUTH_EXPIRED',
                    message: '登录已过期，请重新登录'
                }, '*');
            } else {
                window.location.href = '/login';
            }
            return;
        }
        
        if (response.ok) {
            const blob = await response.blob();
            const url = window.URL.createObjectURL(blob);
            const a = document.createElement('a');
            a.href = url;
            a.download = filename || 'download';
            document.body.appendChild(a);
            a.click();
            window.URL.revokeObjectURL(url);
            document.body.removeChild(a);
            if (onSuccess) onSuccess();
        } else {
            const data = await response.json();
            if (onFail) {
                onFail(data.message);
            } else {
                dialog.error(data.message);
            }
        }
    } catch (error) {
        if (onFail) {
            onFail(error);
        } else {
            dialog.error(error);
        }
    } finally {
        if (onComplete) onComplete();
    }
}

// 通用请求方法
async function request(url, options = {}, onSuccess, onFail, onComplete) {
    try {
        const defaultOptions = {
            method: 'GET',
            headers: { 'Content-Type': 'application/json;charset=UTF-8' }
        };
        
        const finalOptions = { ...defaultOptions, ...options };
        
        const response = await fetch(url, finalOptions);
        
        // 检查认证状态
        if (response.status === 401) {
            localStorage.removeItem('token');
            if (window.parent !== window) {
                window.parent.postMessage({
                    type: 'AUTH_EXPIRED',
                    message: '登录已过期，请重新登录'
                }, '*');
            } else {
                window.location.href = '/login';
            }
            return;
        }
        
        const data = await response.json();
        if (data.code === 0) {
            if (onSuccess) onSuccess(data);
        } else {
            if (onFail) {
                onFail(data.message);
            } else {
                dialog.error(data.message);
            }
        }
    } catch (error) {
        if (onFail) {
            onFail(error);
        } else {
            dialog.error(error);
        }
    } finally {
        if (onComplete) onComplete();
    }
}

class FileUploader {
    constructor(options) {
        // 解构配置参数
        const {
            fileUpload,          // <input type="file">
            fileUploadBtn,       // 拖拽区域按钮或容器
            fileUploadContainer, // 包含文件名显示的容器
            fileName,            // 显示文件名的元素
            fileClearBtn         // 清除按钮
        } = options;
        // 保存引用
        this.fileUpload = fileUpload;
        this.fileUploadBtn = fileUploadBtn;
        this.fileUploadContainer = fileUploadContainer;
        this.fileName = fileName;
        this.fileClearBtn = fileClearBtn;

        // 绑定方法
        this.preventDefaults = this.preventDefaults.bind(this);
        this.highlight = this.highlight.bind(this);
        this.unhighlight = this.unhighlight.bind(this);
        this.handleDrop = this.handleDrop.bind(this);
        this.updateFileName = this.updateFileName.bind(this);
        this.handleFileClear = this.handleFileClear.bind(this);

        // 初始化事件监听器
        this.init();
    }

    init() {
        // 文件选择框改变事件
        this.fileUpload.addEventListener('change', () => {
            this.updateFileName(this.fileUpload.files);
        });

        // 清除按钮点击事件
        this.fileClearBtn.addEventListener('click', this.handleFileClear);

        // 拖拽事件（阻止默认行为）
        ['dragenter', 'dragover', 'dragleave', 'drop'].forEach(eventName => {
            this.fileUploadBtn.addEventListener(eventName, this.preventDefaults, false);
        });

        // 高亮样式
        ['dragenter', 'dragover'].forEach(eventName => {
            this.fileUploadBtn.addEventListener(eventName, this.highlight, false);
        });

        // 取消高亮
        ['dragleave', 'drop'].forEach(eventName => {
            this.fileUploadBtn.addEventListener(eventName, this.unhighlight, false);
        });

        // drop 上传处理
        this.fileUploadBtn.addEventListener('drop', this.handleDrop, false);
    }

    preventDefaults(e) {
        e.preventDefault();
        e.stopPropagation();
    }

    highlight() {
        this.fileUploadBtn.style.borderColor = '#8B0000';
        this.fileUploadBtn.style.backgroundColor = '#fff8f8';
    }

    unhighlight() {
        if (!this.fileUploadContainer.classList.contains('has-file')) {
            this.fileUploadBtn.style.borderColor = '#ccc';
            this.fileUploadBtn.style.backgroundColor = '#f9f9f9';
        }
    }

    handleDrop(e) {
        const files = e.dataTransfer.files;
        this.updateFileName(files);
    }

    updateFileName(files) {
        if (files.length > 0) {
            this.fileUploadContainer.classList.add('has-file');
            this.fileName.textContent = files[0].name;

            if (files.length > 1) {
                this.fileName.textContent += ` 和其他 ${files.length - 1} 个文件`;
            }

            // 高亮按钮样式
            this.fileUploadBtn.style.borderColor = '#8B0000';
            this.fileUploadBtn.style.backgroundColor = '#fff8f8';
        } else {
            this.clearFileSelection();
        }
    }

    clearFileSelection() {
        this.fileUpload.value = '';
        this.fileUploadContainer.classList.remove('has-file');
        this.fileName.textContent = '';

        this.fileUploadBtn.style.borderColor = '#ccc';
        this.fileUploadBtn.style.backgroundColor = '#f9f9f9';
    }

    handleFileClear(e) {
        this.preventDefaults(e);
        this.clearFileSelection();
    }
}

// 初始化全局dialog对象
if (!window.dialog) {
    window.dialog = new Dialog();
}

