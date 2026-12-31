/**
 * 模态窗体组件
 */
class EditModal {
  constructor() {
    // 创建模态窗体DOM元素
    this.modal = document.createElement('div');
    this.modal.className = 'edit-modal';
    this.modal.style.position = 'absolute';
    this.modal.style.top = '0';
    this.modal.style.left = '0';
    this.modal.style.width = '100%';
    this.modal.style.height = '100%';
    this.modal.style.backgroundColor = 'white';
    this.modal.style.boxShadow = '0 4px 8px rgba(0, 0, 0, 0.2)';
    this.modal.style.zIndex = '1000';
    this.modal.style.display = 'none';
    this.modal.style.fontFamily = '"Segoe UI", Tahoma, Geneva, Verdana, sans-serif, "SimSun", "宋体"';
    this.modal.style.boxSizing = 'border-box';
    this.modal.style.fontSize = '12px';
    
    // 创建头部
    this.header = document.createElement('div');
    this.header.className = 'edit-header';
    this.header.style.height = '45px';
    this.header.style.width = '100%';
    this.header.style.borderBottom = '1px solid #ddd';
    this.header.style.display = 'flex';
    this.header.style.justifyContent = 'space-between';
    this.header.style.alignItems = 'center';
    this.header.style.background = 'linear-gradient(to bottom, #f0f0f0, #e0e0e0)';
    this.header.style.boxSizing = 'border-box';
    this.header.style.padding = '20px';
    this.header.style.position = 'relative';
    
    // 创建标题
    this.title = document.createElement('h3');
    this.title.style.margin = '0';
    this.title.style.fontSize = '16px';
    this.title.style.color = '#cc0000';
    this.title.style.fontWeight = 'bold';
    this.title.style.boxSizing = 'border-box';
    this.title.style.textShadow = '2px 2px 2px rgba(139, 0, 0, 0.1)';
    
    // 创建关闭按钮
    this.closeBtn = document.createElement('button');
    this.closeBtn.innerHTML = '&times;';
    this.closeBtn.style.fontSize = '22px';
    this.closeBtn.style.color = '#8B0000';
    this.closeBtn.style.background = 'none';
    this.closeBtn.style.border = 'none';
    this.closeBtn.style.cursor = 'pointer';
    this.closeBtn.style.transition = 'all 0.3s ease';
    this.closeBtn.style.padding = '0';
    this.closeBtn.style.margin = '0';
    this.closeBtn.style.lineHeight = '1';
    this.closeBtn.style.boxSizing = 'border-box';
    this.closeBtn.addEventListener('click', () => this.close());
    
    // 添加悬停效果
    this.closeBtn.addEventListener('mouseover', function() {
      this.style.color = '#cc0000';
    });
    
    this.closeBtn.addEventListener('mouseout', function() {
      this.style.color = '#8B0000';
    });
    
    // 将标题和关闭按钮添加到头部
    this.header.appendChild(this.title);
    this.header.appendChild(this.closeBtn);
    
    // 创建内容区域
    this.body = document.createElement('div');
    this.body.className = 'edit-body';
    this.body.style.height = 'calc(100% - 45px)'; // 默认只减去头部高度
    this.body.style.width = '100%';
    this.body.style.overflow = 'hidden'; // 内容过多时显示滚动条
    this.body.style.boxSizing = 'border-box';
    
    // 创建底部
    this.footer = document.createElement('div');
    this.footer.className = 'edit-footer';
    this.footer.style.width = '100%';
    this.footer.style.borderTop = '1px solid #ccc';
    this.footer.style.display = 'none';
    this.footer.style.justifyContent = 'flex-end';
    this.footer.style.alignItems = 'center';
    this.footer.style.padding = '5px 40px';
    // this.footer.style.backgroundColor = '#f5f5f5';
    this.footer.style.backgroundColor = 'white';
    this.footer.style.boxSizing = 'border-box';
    this.footer.style.height = '50px';
    
    // 将三个部分添加到模态窗体
    this.modal.appendChild(this.header);
    this.modal.appendChild(this.body);
    this.modal.appendChild(this.footer);

    // 保存容器元素引用
    this.container = null;
    
    // 保存iframe引用
    this.iframe = null;
    
    // 创建ResizeObserver实例
    this.resizeObserver = null;
  }
  
  /**
   * 打开模态窗体
   * @param {HTMLElement} container - 容器元素
   * @param {string} url - 要加载的URL
   * @param {string} title - 模态窗体标题
   */
  open(container, url, title = '') {
    // 保存容器引用
    this.container = container;
    
    // 设置标题
    this.title.textContent = title;
    
    // 创建iframe
    this.iframe = document.createElement('iframe');
    this.iframe.style.width = '100%';
    this.iframe.style.height = '100%';
    this.iframe.style.border = 'none';
    this.iframe.style.boxSizing = 'border-box';
    this.iframe.src = url;
    
    // 清空并添加iframe到内容区域
    this.body.innerHTML = '';
    this.body.appendChild(this.iframe);
    
    // 将模态窗体添加到容器中
    container.appendChild(this.modal);
    
    // 设置模态窗体样式
    this.modal.style.display = 'block';
    
    // 设置容器相对定位，以便模态窗体可以覆盖
    const originalPosition = window.getComputedStyle(container).position;
    if (originalPosition === 'static') {
      container.style.position = 'relative';
      this.originalPosition = 'static';
    } else {
      this.originalPosition = originalPosition;
    }
    
    // 添加ResizeObserver监听容器尺寸变化
    this.resizeObserver = new ResizeObserver(entries => {
      for (let entry of entries) {
        if (entry.target === this.container) {
          this.updateSize();
        }
      }
    });
    
    // 开始监听容器尺寸变化
    this.resizeObserver.observe(container);
  }
  
  /**
   * 打开模态窗体并可设置隐藏header或footer
   * @param {HTMLElement} container - 容器元素
   * @param {string} url - 要加载的URL
   * @param {string} title - 模态窗体标题
   * @param {Object} options - 配置选项
   * @param {boolean} options.showHeader - 是否显示头部，默认为true
   * @param {boolean} options.showFooter - 是否显示底部，默认为false
   */
  openWithOptions(container, url, title = '', options = {}) {
    if(!container){
      container=document.body;
    }
    // 默认选项
    const defaultOptions = {
      showHeader: true,
      showFooter: false
    };
    
    // 合并选项
    const mergedOptions = {...defaultOptions, ...options};
    
    // 基本打开操作
    this.open(container, url, title);
    
    // 根据选项设置header显示状态
    if (!mergedOptions.showHeader) {
      this.header.style.display = 'none';
      // 如果隐藏header，调整body高度
      this.body.style.height = mergedOptions.showFooter ? 'calc(100% - 50px)' : '100%';
    }
    
    // 根据选项设置footer显示状态
    if (mergedOptions.showFooter) {
      this.footer.style.display = 'flex';
      // 如果显示footer，调整body高度
      this.body.style.height = mergedOptions.showHeader ? 'calc(100% - 95px)' : 'calc(100% - 50px)';
    } else {
      this.footer.style.display = 'none';
    }
  }
  
  /**
   * 更新模态窗体尺寸
   */
  updateSize() {
    if (this.container && this.modal) {
      const containerRect = this.container.getBoundingClientRect();
      // 确保模态窗体尺寸和容器一致
      this.modal.style.width = `${containerRect.width}px`;
      this.modal.style.height = `${containerRect.height}px`;
    }
  }
  
  /**
   * 关闭模态窗体
   */
  close() {
    // 停止监听容器尺寸变化
    if (this.resizeObserver) {
      this.resizeObserver.disconnect();
      this.resizeObserver = null;
    }
    
    if (this.modal && this.modal.parentNode) {
      this.modal.parentNode.removeChild(this.modal);
      
      // 还原容器的定位方式
      if (this.container && this.originalPosition) {
        this.container.style.position = this.originalPosition;
      }
    }
  }

  getDcomment(){
    return this.iframe.contentDocument;
  }

  /**
   * 添加按钮到底部
   * @param {string} text - 按钮文本
   * @param {Function} callback - 点击回调函数
   * @param {string} className - 按钮类名
   */
  addButton(text, callback, className = '') {
    // 显示footer
    this.footer.style.display = 'flex';
    
    // 调整body高度，减去footer高度
    this.body.style.height = 'calc(100% - 95px)'; // 减去头部45px和底部50px的高度
    
    const button = document.createElement('button');
    button.textContent = text;
    button.className = className;
    button.style.marginLeft = '10px';
    button.style.padding = '8px 16px';
    button.style.backgroundColor = '#800000';
    button.style.color = 'white';
    button.style.border = 'none';
    button.style.cursor = 'pointer';
    button.style.borderRadius = '0';
    button.style.fontFamily = '"Segoe UI", Tahoma, Geneva, Verdana, sans-serif, "SimSun", "宋体"';
    button.style.fontSize = '12px';
    button.style.boxSizing = 'border-box';
    button.addEventListener('click', callback);
    
    // 添加悬停效果
    button.addEventListener('mouseover', function() {
      this.style.backgroundColor = '#600000';
    });
    
    button.addEventListener('mouseout', function() {
      this.style.backgroundColor = '#800000';
    });
    
    this.footer.appendChild(button);
    return button;
  }
}