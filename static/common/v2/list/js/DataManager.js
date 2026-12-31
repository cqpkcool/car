/**
 * 8、数据管理器类
 * 继承自SplitterManager，实现数据管理相关功能
 */
class DataManager extends SplitterManager {
    constructor(config) {
        super(config);
        this.dataCache = {};
        this.dataListeners = [];
        this.init();
    }

    /**
     * 初始化应用
     */
    init() {
        // 初始化各个组件
        this.initOperationButtons();
        this.initSearchForm();
        this.initTable();
        this.initPagination();
        this.initEventListeners();
        this.initSplitter();

        // 加载初始数据
        this.loadData();
    }

    /**
     * 加载数据
     */
    loadData() {
        if(!this.config||
            !this.config.table||
            !this.config.table.columns||
            this.config.table.columns.length<1||
            !this.config.table.requst){
            return;
        }
        // 显示加载中状态
        this.showLoading();
        // 构建请求参数
        const params = {
            pageSize: this.pageSize,
            page: this.currentPage,
            searchCondition: this.searchParams
        };

        // 如果有排序
        if (this.sortField) {
            params.sort = this.sortField;
            params.order = this.sortOrder;
        }

        // 获取请求配置
        const requestConfig = this.config.table.requst || {};
        const url = requestConfig.url;
        const method = requestConfig.method || 'GET';

        // 执行请求前的回调
        if (typeof requestConfig.before === 'function') {
            const beforeResult = requestConfig.before(params);
            if (beforeResult === false) return;
        }

        // 发送请求
        this.sendRequest(url, method, params)
            .then(response => {
                // 更新表格数据
                this.tableData = response.data.list || [];
                this.totalRecords = response.data.total || 0;

                // 缓存数据
                this.cacheData(response.data);

                // 渲染表格数据
                this.renderTableData();

                // 更新分页信息
                this.updatePagination();

            })
            .catch(error => {
                console.error('加载数据失败', error);

                // 显示错误信息
                this.showError(error.message || '加载数据失败');

                // 请求失败回调
                if (typeof requestConfig.error === 'function') {
                    requestConfig.error(error);
                }
            })
            .finally(() => {
                // 隐藏加载中状态
                this.hideLoading();

                // 请求完成回调
                if (typeof requestConfig.complete === 'function') {
                    requestConfig.complete();
                }
            });
    }

    /**
     * 缓存数据
     * @param {Object} data 数据对象
     */
    cacheData(data) {
        // 缓存列表数据
        if (data.list && Array.isArray(data.list)) {
            data.list.forEach(item => {
                if (item.id) {
                    this.dataCache[item.id] = item;
                }
            });
        }

        // 缓存其他数据
        if (data.other) {
            this.dataCache.other = data.other;
        }
    }

    /**
     * 获取缓存数据
     * @param {string|number} id 数据ID
     * @returns {Object|null} 缓存的数据对象
     */
    getCachedData(id) {
        return this.dataCache[id] || null;
    }

    /**
     * 清除缓存数据
     * @param {string|number} [id] 数据ID，如果不提供则清除所有缓存
     */
    clearCache(id) {
        if (id) {
            delete this.dataCache[id];
        } else {
            this.dataCache = {};
        }
    }

    /**
     * 添加数据监听器
     * @param {Function} listener 监听器函数
     */
    addDataListener(listener) {
        if (typeof listener === 'function' && !this.dataListeners.includes(listener)) {
            this.dataListeners.push(listener);
        }
    }

    /**
     * 移除数据监听器
     * @param {Function} listener 监听器函数
     */
    removeDataListener(listener) {
        const index = this.dataListeners.indexOf(listener);
        if (index !== -1) {
            this.dataListeners.splice(index, 1);
        }
    }

    /**
     * 通知数据监听器
     * @param {string} event 事件名称
     * @param {Object} data 事件数据
     */
    notifyDataListeners(event, data) {
        this.dataListeners.forEach(listener => {
            try {
                listener(event, data);
            } catch (error) {
                console.error('数据监听器执行错误', error);
            }
        });
    }

    /**
     * 导入Excel文件
     * @param {Object} button 按钮配置
     * @param {HTMLElement} btn 按钮元素
     */
    importToExcel(button, btn) {
        const fileInput = document.createElement('input');
        fileInput.type = 'file';
        fileInput.accept = '.xlsx, .xls';
        fileInput.style.display = 'none';
        document.body.appendChild(fileInput);
        fileInput.click();

        fileInput.addEventListener('change', (e) => {
            if (fileInput.files.length === 0) {
                document.body.removeChild(fileInput);
                return;
            }

            const formData = new FormData();
            formData.append('file', fileInput.files[0]);
            
            this.setButtonLoading(btn, true);
            
            const dialog = window.dialog || { 
                success: (msg) => dialog.dialog.alert(msg), 
                error: (msg) => dialog.alert(msg)
            };
            
            fetch(button.url, {
                method: button.method || 'POST',
                body: formData
            })
            .then(response => {
                if (!response.ok) throw new Error('导入失败');
                return response.json();
            })
            .then(() => {
                dialog.success('导入成功');
                this.loadData();
                this.notifyDataListeners('import', { success: true });
            })
            .catch(error => {
                dialog.error('导入失败：' + (error.message || '请检查文件格式是否正确'));
                this.notifyDataListeners('import', { success: false, error });
                console.error('导入错误:', error);
            })
            .finally(() => {
                this.setButtonLoading(btn, false);
                document.body.removeChild(fileInput);
            });
        });
    }

    /**
     * 导出Excel文件
     * @param {Object} button 按钮配置
     * @param {HTMLElement} btn 按钮元素
     * @param {Object} data 导出数据
     */
    exportToExcel(button, btn, data) {
        this.setButtonLoading(btn, true);
        
        fetch(button.url, {
            method: button.method,
            headers: {
                'Content-Type': 'application/json;charset=UTF-8'
            },
            body: JSON.stringify(data)
        })
        .then(response => {
            if (!response.ok) throw new Error('导出失败');
            return response.blob();
        })
        .then(blob => {
            this.downloadFile(blob, this.config.title + '.xlsx');
            this.notifyDataListeners('export', { success: true });
        })
        .catch(error => {
            const dialog = window.dialog || { error: (msg) => dialog.alert(msg) };
            dialog.error('导出失败，请稍后重试');
            this.notifyDataListeners('export', { success: false, error });
        })
        .finally(() => {
            this.setButtonLoading(btn, false);
        });
    }

    /**
     * 执行按钮操作
     * @param {Object} button 按钮配置
     * @param {HTMLElement} btn 按钮元素
     * @param {Object} data 操作数据
     */
    executeButtonAction(button, btn, data = null) {
        const selectedData = data || this.getSelectedRows();
        
        const operations = {
            add: () => this.operation.add(button),
            detail: () => {
                if (selectedData.length !== 1) {
                    dialog.alert('请选择一条记录进行查看');
                    return;
                }
                this.operation.detail(button, selectedData[0]);
            },
            edit: () => {
                if (selectedData.length !== 1) {
                    dialog.alert('请选择一条记录进行修改');
                    return;
                }
                this.operation.edit(button, selectedData[0]);
            },
            delete: () => {
                if (selectedData.length === 0) {
                    dialog.alert('请至少选择一条记录进行删除');
                    return;
                }
                dialog.confirm("确定","确定要删除选中的记录吗？", () => {
                    this.sendRequest(button.api.url + selectedData[0].id, button.api.method, null)
                        .then(() => {
                            this.loadData();
                            this.notifyDataListeners('delete', { success: true, data: selectedData });
                        })
                        .catch(error => {
                            dialog.alert('失败: ' + error.message);
                            this.notifyDataListeners('delete', { success: false, error, data: selectedData });
                        });
                }, () => {});
            },
            export: () => {
                const params = {
                    pageSize: this.pageSize,
                    page: this.currentPage,
                    searchCondition: this.searchParams
                };
                dialog.confirm("确定","确定要导记录？", () => {
                    this.exportToExcel(button, btn, params);
                });
            },
            import: () => this.importToExcel(button, btn),
            refresh: () => this.loadData()
        };

        if (operations[button.operation]) {
            operations[button.operation]();
        } else {
            this.defaultOperation(button.operation, button, btn);
        }
    }
} 