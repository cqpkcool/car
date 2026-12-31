/**
 * dlg-modal.js - 模态窗体组件
 * 实现各种对话框：警告对话框、确认对话框、提示对话框、自定义对话框、模态对话框
 */

class DlgModal {
  constructor() {
    this.modalContainer = null;
    this.lastParentElement = null; // 添加保存最后一次使用的父元素
    this.init();
  }

  /**
   * 初始化模态窗体容器
   */
  init() {
    // 检查是否已存在模态容器
    if (document.getElementById('dlg-modal-container')) {
      this.modalContainer = document.getElementById('dlg-modal-container');
      return;
    }

    // 创建模态容器
    this.modalContainer = document.createElement('div');
    this.modalContainer.id = 'dlg-modal-container';
    this.modalContainer.className = 'dialog-overlay';
    document.body.appendChild(this.modalContainer);
  }

  /**
   * 警告对话框
   * @param {string} message - 显示的消息
   * @param {Function} callback - 点击确定后的回调函数
   * @param {HTMLElement} parentElement - 父元素，对话框将在此元素上弹出
   */
  alert(message, callback, parentElement) {
    // 如果没有指定父元素，则传递null，显示在屏幕中央
    // 保存当前父元素以便下次使用
    this.lastParentElement = parentElement;
    
    const modal = this._createModalBase();
    modal.classList.add('dialog-warning');
    
    const content = document.createElement('div');
    content.innerHTML = `
      <div class="dialog-header">
        <div class="dialog-title">提示</div>
        <button class="dialog-close" id="dlg-alert-close">&times;</button>
      </div>
      <div class="dialog-body">
        <p>${message}</p>
      </div>
      <div class="dialog-footer">
        <button class="btn" id="dlg-alert-confirm">确定</button>
      </div>
    `;
    
    modal.appendChild(content);
    this._appendToContainer(modal, parentElement);
    
    document.getElementById('dlg-alert-confirm').addEventListener('click', () => {
      this.close();
      if (typeof callback === 'function') {
        callback();
      }
    });

    document.getElementById('dlg-alert-close').addEventListener('click', () => {
      this.close();
    });
  }

  /**
   * 确认对话框
   * @param {string} message - 显示的消息
   * @param {Function} confirmCallback - 点击确定后的回调函数
   * @param {Function} cancelCallback - 点击取消后的回调函数
   * @param {HTMLElement} parentElement - 父元素，对话框将在此元素上弹出
   */
  confirm(message, confirmCallback, cancelCallback, parentElement) {
    // 如果没有指定父元素，则传递null，显示在屏幕中央
    // 保存当前父元素以便下次使用
    this.lastParentElement = parentElement;
    
    const modal = this._createModalBase();
    modal.classList.add('dialog-confirm');
    
    const content = document.createElement('div');
    content.innerHTML = `
      <div class="dialog-header">
        <div class="dialog-title">确认操作</div>
        <button class="dialog-close" id="dlg-confirm-x">&times;</button>
      </div>
      <div class="dialog-body">
        <div class="confirm-icon">!</div>
        <p>${message}</p>
      </div>
      <div class="dialog-footer">
        <button class="btn btn-secondary" id="dlg-confirm-cancel">取消</button>
        <button class="btn btn-warning" id="dlg-confirm-ok">确定</button>
      </div>
    `;
    
    modal.appendChild(content);
    this._appendToContainer(modal, parentElement);
    
    document.getElementById('dlg-confirm-ok').addEventListener('click', () => {
      this.close();
      if (typeof confirmCallback === 'function') {
        confirmCallback();
      }
    });
    
    document.getElementById('dlg-confirm-cancel').addEventListener('click', () => {
      this.close();
      if (typeof cancelCallback === 'function') {
        cancelCallback();
      }
    });

    document.getElementById('dlg-confirm-x').addEventListener('click', () => {
      this.close();
      if (typeof cancelCallback === 'function') {
        cancelCallback();
      }
    });
  }

  /**
   * 提示对话框
   * @param {string} message - 显示的消息
   * @param {string} defaultValue - 输入框的默认值
   * @param {Function} callback - 回调函数，参数为用户输入的值
   * @param {HTMLElement} parentElement - 父元素，对话框将在此元素上弹出
   */
  prompt(message, defaultValue = '', callback, parentElement) {
    // 如果没有指定父元素，则传递null，显示在屏幕中央
    // 保存当前父元素以便下次使用
    this.lastParentElement = parentElement;
    
    const modal = this._createModalBase();
    modal.classList.add('dialog-form');
    
    const content = document.createElement('div');
    content.innerHTML = `
      <div class="dialog-header">
        <div class="dialog-title">请输入</div>
        <button class="dialog-close" id="dlg-prompt-x">&times;</button>
      </div>
      <div class="dialog-body">
        <div class="form-group">
          <label>${message}</label>
          <input type="text" id="dlg-prompt-input" value="${defaultValue}" />
        </div>
      </div>
      <div class="dialog-footer">
        <button class="btn btn-secondary" id="dlg-prompt-cancel">取消</button>
        <button class="btn" id="dlg-prompt-ok">确定</button>
      </div>
    `;
    
    modal.appendChild(content);
    this._appendToContainer(modal, parentElement);
    
    // 自动聚焦输入框
    setTimeout(() => {
      document.getElementById('dlg-prompt-input').focus();
    }, 100);
    
    document.getElementById('dlg-prompt-ok').addEventListener('click', () => {
      const value = document.getElementById('dlg-prompt-input').value;
      this.close();
      if (typeof callback === 'function') {
        callback(value);
      }
    });
    
    document.getElementById('dlg-prompt-cancel').addEventListener('click', () => {
      this.close();
      if (typeof callback === 'function') {
        callback(null);
      }
    });

    document.getElementById('dlg-prompt-x').addEventListener('click', () => {
      this.close();
      if (typeof callback === 'function') {
        callback(null);
      }
    });
  }

  /**
   * 自定义对话框
   * @param {Object} options - 配置选项
   * @param {string} options.title - 对话框标题
   * @param {string|HTMLElement} options.content - 对话框内容
   * @param {Array} options.buttons - 按钮配置
   * @param {Object} options.style - 自定义样式
   * @param {string} options.dialogClass - 对话框额外的样式类名
   * @param {HTMLElement} options.parentElement - 父元素，对话框将在此元素上弹出
   */
  custom(options) {
    const defaultOptions = {
      title: '提示',
      content: '',
      buttons: [
        { text: '确定', type: '', handler: () => this.close() }
      ],
      style: {},
      dialogClass: '',
      parentElement: null
    };
    
    const opts = { ...defaultOptions, ...options };
    
    // 保存当前父元素以便下次使用
    this.lastParentElement = opts.parentElement;
    
    const modal = this._createModalBase();
    
    // 应用自定义样式
    if (opts.style && typeof opts.style === 'object') {
      Object.keys(opts.style).forEach(key => {
        modal.style[key] = opts.style[key];
      });
    }

    // 添加额外的样式类
    if (opts.dialogClass) {
      modal.classList.add(opts.dialogClass);
    }
    
    // 标题
    const header = document.createElement('div');
    header.className = 'dialog-header';
    header.innerHTML = `<div class="dialog-title">${opts.title}</div>`;

    // 添加关闭按钮
    const closeBtn = document.createElement('button');
    closeBtn.className = 'dialog-close';
    closeBtn.innerHTML = '&times;';
    closeBtn.addEventListener('click', () => this.close());
    header.appendChild(closeBtn);
    
    modal.appendChild(header);
    
    // 内容
    const body = document.createElement('div');
    body.className = 'dialog-body';
    if (typeof opts.content === 'string') {
      body.innerHTML = opts.content;
    } else if (opts.content instanceof HTMLElement) {
      body.appendChild(opts.content);
    }
    modal.appendChild(body);
    
    // 按钮
    const footer = document.createElement('div');
    footer.className = 'dialog-footer';
    
    if (Array.isArray(opts.buttons) && opts.buttons.length > 0) {
      opts.buttons.forEach((btn, index) => {
        const button = document.createElement('button');
        const btnClass = btn.type ? `btn btn-${btn.type}` : 'btn';
        button.className = btnClass;
        button.textContent = btn.text;
        button.id = `dlg-custom-btn-${index}`;
        
        button.addEventListener('click', (e) => {
          if (typeof btn.handler === 'function') {
            btn.handler(e);
          }
        });
        
        footer.appendChild(button);
      });
    }
    
    modal.appendChild(footer);
    
    this._appendToContainer(modal, opts.parentElement);

    // 实现对话框拖动功能
    this._setupDragAndDrop(header);
  }

  /**
   * 关闭当前对话框
   */
  close() {
    while (this.modalContainer.firstChild) {
      this.modalContainer.removeChild(this.modalContainer.firstChild);
    }
    this.modalContainer.classList.remove('show');
    
    // 确保容器回到document.body
    if (this.modalContainer.parentElement !== document.body) {
      document.body.appendChild(this.modalContainer);
    }
    
    // 重置容器样式
    this.modalContainer.style.position = 'fixed';
    this.modalContainer.style.top = '0';
    this.modalContainer.style.left = '0';
    this.modalContainer.style.right = '0';
    this.modalContainer.style.bottom = '0';
    this.modalContainer.style.zIndex = '1000'; // 恢复默认z-index
  }

  /**
   * 创建模态基础元素
   * @private
   * @returns {HTMLElement} 模态基础元素
   */
  _createModalBase() {
    const modal = document.createElement('div');
    modal.className = 'dialog';
    
    // 添加动画样式
    if (!document.getElementById('dlg-modal-style')) {
      const style = document.createElement('style');
      style.id = 'dlg-modal-style';
      style.textContent = `
        /* 对话框遮罩层 */
        .dialog-overlay {
            position: fixed;
            top: 0;
            left: 0;
            right: 0;
            bottom: 0;
            display: none;
            z-index: 1000;
            background: rgba(0, 0, 0, 0.5);
        }

        /* 基础对话框 */
        .dialog {
            background: white;
            border-radius: 8px;
            box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
            width: 400px;
            max-width: 90%;
            position: fixed;
            left: 50%;
            top: 50%;
            transform: translate(-50%, -50%);
            display: none;
            z-index: 1001;
        }

        .dialog-header {
            background: linear-gradient(to bottom, #8B0000, #660000);
            color: white;
            padding: 12px 15px;
            border-radius: 8px 8px 0 0;
            display: flex;
            align-items: center;
            justify-content: space-between;
            text-shadow: 1px 1px 2px rgba(0, 0, 0, 0.5);
            cursor: move;
            user-select: none;
        }

        .dialog-title {
            font-size: 16px;
            font-weight: bold;
        }

        .dialog-close {
            background: none;
            border: none;
            color: white;
            font-size: 20px;
            cursor: pointer;
            padding: 0 5px;
            text-shadow: 1px 1px 2px rgba(0, 0, 0, 0.5);
        }

        .dialog-body {
            padding: 20px;
            color: #666;
            line-height: 1.5;
        }

        .dialog-footer {
            padding: 15px;
            border-top: 1px solid #eee;
            display: flex;
            justify-content: flex-end;
            gap: 10px;
        }

        /* 警告对话框 */
        .dialog-warning .dialog-header {
            background: linear-gradient(to bottom, #f57c00, #e65100);
        }

        /* 错误对话框 */
        .dialog-error .dialog-header {
            background: linear-gradient(to bottom, #d32f2f, #b71c1c);
        }

        /* 成功对话框 */
        .dialog-success .dialog-header {
            background: linear-gradient(to bottom, #388e3c, #1b5e20);
        }

        /* 确认对话框 */
        .dialog-confirm .dialog-body {
            display: flex;
            align-items: center;
            gap: 15px;
        }

        .confirm-icon {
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
        .dialog-form .form-group {
            margin-bottom: 15px;
        }

        .form-group label {
            display: block;
            margin-bottom: 5px;
            color: #333;
            font-size: 14px;
        }

        .form-group input,
        .form-group select,
        .form-group textarea {
            width: 100%;
            padding: 8px;
            border: 1px solid #ddd;
            border-radius: 4px;
            font-size: 14px;
        }

        .form-group input:focus,
        .form-group select:focus,
        .form-group textarea:focus {
            border-color: #8B0000;
            outline: none;
            box-shadow: 0 0 0 2px rgba(139, 0, 0, 0.1);
        }

        /* 加载对话框 */
        .dialog-loading .dialog-body {
            display: flex;
            flex-direction: column;
            align-items: center;
            gap: 15px;
        }

        .loading-spinner {
            width: 40px;
            height: 40px;
            border: 3px solid #f3f3f3;
            border-top: 3px solid #8B0000;
            border-radius: 50%;
            animation: spin 1s linear infinite;
        }

        @keyframes spin {
            0% { transform: rotate(0deg); }
            100% { transform: rotate(360deg); }
        }

        /* 按钮样式 */
        .btn {
            padding: 8px 16px;
            border-radius: 4px;
            cursor: pointer;
            font-size: 14px;
            border: none;
            transition: all 0.2s;
            text-shadow: 1px 1px 1px rgba(0, 0, 0, 0.1);
            background: linear-gradient(to bottom, #8B0000, #660000);
            color: white;
        }

        .btn:hover {
            background: linear-gradient(to bottom, #990000, #770000);
            box-shadow: 0 2px 4px rgba(139, 0, 0, 0.2);
        }

        .btn-secondary {
            background: linear-gradient(to bottom, #4c4c4c, #2c2c2c);
        }

        .btn-secondary:hover {
            background: linear-gradient(to bottom, #5c5c5c, #3c3c3c);
        }

        .btn-warning {
            background: linear-gradient(to bottom, #f57c00, #e65100);
        }

        .btn-warning:hover {
            background: linear-gradient(to bottom, #ff8f00, #f57c00);
        }

        .btn-error {
            background: linear-gradient(to bottom, #d32f2f, #b71c1c);
        }

        .btn-error:hover {
            background: linear-gradient(to bottom, #e53935, #c62828);
        }

        .show {
            display: block !important;
        }
      `;
      document.head.appendChild(style);
    }
    
    return modal;
  }

  /**
   * 将对话框附加到容器中，支持父元素
   * @private
   * @param {HTMLElement} modal - 对话框元素
   * @param {HTMLElement} parentElement - 可选的父元素
   */
  _appendToContainer(modal, parentElement) {
    // 始终将模态容器保持在body中，确保对话框显示在屏幕中央
    if (this.modalContainer.parentElement !== document.body) {
      document.body.appendChild(this.modalContainer);
    }
    
    // 移除可能存在的父元素相关类
    this.modalContainer.classList.remove('dialog-overlay-parent');
    modal.classList.remove('dialog-parent');
    
    // 添加到容器
    this.modalContainer.appendChild(modal);
    this.modalContainer.classList.add('show');
    modal.classList.add('show');
    
    // 如果指定了父元素，确保对话框的z-index高于父元素
    if (parentElement && parentElement instanceof HTMLElement && parentElement !== document.body) {
      // 获取父元素的z-index
      const parentZIndex = window.getComputedStyle(parentElement).zIndex;
      const zIndexValue = (parentZIndex !== 'auto' && !isNaN(parseInt(parentZIndex))) 
        ? parseInt(parentZIndex) + 10 
        : 1000;
      
      // 设置更高的z-index确保对话框在父元素上层
      this.modalContainer.style.zIndex = zIndexValue;
      modal.style.zIndex = zIndexValue + 1;
    }
  }

  /**
   * 设置对话框拖动功能
   * @private
   * @param {HTMLElement} header - 对话框头部元素
   */
  _setupDragAndDrop(header) {
    let isDragging = false;
    let currentX;
    let currentY;
    let initialX;
    let initialY;
    let xOffset = 0;
    let yOffset = 0;

    header.addEventListener('mousedown', dragStart);
    document.addEventListener('mousemove', drag);
    document.addEventListener('mouseup', dragEnd);

    function dragStart(e) {
      const dialog = header.closest('.dialog');
      if (e.target === header || e.target.classList.contains('dialog-title')) {
        isDragging = true;
        
        // 获取对话框当前位置
        const transform = window.getComputedStyle(dialog).transform;
        const matrix = new DOMMatrix(transform);
        xOffset = matrix.m41;
        yOffset = matrix.m42;
        
        initialX = e.clientX - xOffset;
        initialY = e.clientY - yOffset;
      }
    }

    function drag(e) {
      if (isDragging) {
        e.preventDefault();
        const dialog = header.closest('.dialog');
        
        currentX = e.clientX - initialX;
        currentY = e.clientY - initialY;

        xOffset = currentX;
        yOffset = currentY;

        dialog.style.transform = `translate(${currentX}px, ${currentY}px)`;
      }
    }

    function dragEnd() {
      isDragging = false;
    }
  }
}

// ESC键关闭对话框
document.addEventListener('keydown', (e) => {
  if (e.key === 'Escape') {
    document.querySelectorAll('.dialog.show').forEach(dialog => {
      dialog.classList.remove('show');
    });
    document.querySelector('.dialog-overlay').classList.remove('show');
  }
});