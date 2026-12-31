/**
 * 1、基础管理器类
 * 提供基础属性和方法
 */
class BaseManager {
    constructor(config) {
        // 初始化配置
        this.config = config;
        this.searchParams = {};
        this.tableData = [];
        this.currentPage = config.pagination?.currentPage || 1;
        this.pageSize = config.pagination?.pageSize || 10;
        this.totalRecords = 0;
        this.sortField = '';
        this.sortOrder = '';
        this.selectedRows = [];

        // 确保分页配置存在
        if (!this.config.pagination) {
            this.config.pagination = {};
        }

        // 设置默认的页面大小选项
        if (!this.config.pagination.pageSizeOptions || !Array.isArray(this.config.pagination.pageSizeOptions)) {
            this.config.pagination.pageSizeOptions = [30, 40, 50, 100];
        }
    }

    /**
     * 设置操作对象
     * @param {Object} operation 操作对象
     */
    setOperation(operation) {
        this.operation = operation;
    }

    /**
     * 下载文件
     * @param {Blob} blob 文件数据
     * @param {string} filename 文件名
     */
    downloadFile(blob, filename) {
        const url = window.URL.createObjectURL(blob);
        const a = document.createElement('a');
        a.style.display = 'none';
        a.href = url;
        a.download = filename;
        document.body.appendChild(a);
        a.click();
        window.URL.revokeObjectURL(url);
        document.body.removeChild(a);
    }

    /**
     * 设置按钮的加载状态
     * @param {HTMLElement|Object} button 要设置加载状态的按钮元素或按钮配置对象
     * @param {boolean} isLoading 是否显示加载状态
     */
    setButtonLoading(button, isLoading) {
        if (!button) return;
        // 保存按钮原始文本，以便在加载完成后恢复
        if (isLoading && !button.originalText) {
            button.originalText = button.innerHTML;
        }
        
        // 设置加载状态
        if (isLoading) {
            // 添加加载样式类
            if (button.classList && typeof button.classList.add === 'function') {
                button.classList.add('btn-loading');
            }
            
            // 创建加载指示器
            const loadingIcon = document.createElement('span');
            loadingIcon.className = 'btn-loading-icon';
            
            // 设置按钮内容为加载图标和"加载中..."文本
            button.innerHTML = '';
            button.appendChild(loadingIcon);
            button.appendChild(document.createTextNode(' 加载'));
            
            // 禁用按钮
            button.disabled = true;
        } else {
            // 移除加载样式类
            if (button.classList && typeof button.classList.remove === 'function') {
                button.classList.remove('btn-loading');
            }
            
            // 恢复按钮原始文本
            if (button.originalText) {
                button.innerHTML = button.originalText;
                delete button.originalText;
            }
            
            // 启用按钮
            button.disabled = false;
        }
    }

    /**
     * 发送AJAX请求
     * @param {string} url 请求URL
     * @param {string} method 请求方法
     * @param {Object} data 请求数据
     * @returns {Promise} 请求Promise
     */
    sendRequest(url, method, data) {
        return new Promise((resolve, reject) => {
            // 创建XMLHttpRequest对象
            const xhr = new XMLHttpRequest();

            // 配置请求
            xhr.open(method, url, true);

            // 设置请求头
            if (method.toUpperCase() !== 'GET') {
                xhr.setRequestHeader('Content-Type', 'application/json;charset=utf-8');
            }

            if (this.config.headers) {
                Object.entries(this.config.headers).forEach(([key, value]) => {
                    xhr.setRequestHeader(key, value);
                });
            }

            // 监听请求状态变化
            xhr.onreadystatechange = function() {
                if (xhr.readyState === 4) {
                    if (xhr.status >= 200 && xhr.status < 300) {
                        try {
                            const response = JSON.parse(xhr.responseText);
                            if(response.code&&response.code!==0){
                                reject(new Error(response.message));
                                return;
                            }
                            resolve(response);
                        } catch (error) {
                            reject(new Error('解析响应数据失败'));
                        }
                    } else {
                        reject(new Error(`请求失败，状态码：${xhr.status}`));
                    }
                }
            };

            // 监听请求错误
            xhr.onerror = function(e) {
                console.error('网络请求错误:', e);
                reject(new Error('网络错误，请检查您的网络连接或服务器状态'));
            };

            // 添加超时处理
            xhr.timeout = 30000; // 30秒超时
            xhr.ontimeout = function() {
                reject(new Error('请求超时，请稍后重试'));
            };

            // 发送请求
            try {
                if (method.toUpperCase() === 'GET') {
                    // 将数据转换为查询字符串
                    const queryParams = new URLSearchParams();
                    for (const key in data) {
                        if (data.hasOwnProperty(key)) {
                            queryParams.append(key, data[key]);
                        }
                    }

                    const queryString = queryParams.toString();
                    xhr.send(queryString ? null : null);
                } else {
                    // 发送 JSON 数据
                    xhr.send(JSON.stringify(data || {}));
                }
            } catch (error) {
                console.error('发送请求时出错:', error);
                reject(new Error('发送请求失败，请稍后重试'));
            }
        });
    }
} 