/**
 * 4、表格管理器类
 * 继承自SearchManager，实现表格相关功能
 */
class TableManager extends SearchManager {
    constructor(config) {
        super(config);
    }

    /**
     * 初始化表格
     */
    initTable() {
        const tableContainer = document.getElementById('dataTable');
        if(!this.config||
            !this.config.table||
            !this.config.table.columns||
            this.config.table.columns.length<0){
            if(tableContainer){
                tableContainer.remove();
            }
            return;
        }
        // 清空表格容器
        tableContainer.innerHTML = '';

        // 创建表格
        const table = document.createElement('table');
        table.className = 'table';

        // 计算表格总宽度（可见列的宽度总和）
        let totalWidth = 0;
        const columns = this.config.table.columns || [];
        columns.forEach(column => {
            if (column.visible !== false) {
                totalWidth += column.width || 100; // 如果没有设置宽度，默认为100px
            }
        });

        // 设置表格宽度
        if (totalWidth > 0) {
            table.style.width = totalWidth + 'px';
        } else {
            table.style.width = '100%';
        }

        // 创建表头容器
        const thead = document.createElement('thead');

        // 创建表体容器
        const tbody = document.createElement('tbody');
        tbody.id = 'tableBody';

        // 将表头和表体添加到表格
        table.appendChild(thead);
        table.appendChild(tbody);

        // 将表格添加到容器
        tableContainer.appendChild(table);

        // 渲染表头
        this.renderTableHeader(thead);
    }

    /**
     * 渲染表头
     * @param {HTMLElement} thead 表头元素
     */
    renderTableHeader(thead) {
        // 清空表头
        thead.innerHTML = '';

        // 创建表头行
        const headerRow = document.createElement('tr');

        // 获取表格列配置
        const columns = this.config.table.columns || [];

        // 渲染表头
        columns.forEach(column => {
            if (column.checkbox) {
                // 复选框列
                const th = document.createElement('th');
                th.style.width = column.width + 'px';

                const checkbox = document.createElement('input');
                checkbox.type = 'checkbox';
                checkbox.className = 'select-all-checkbox';

                // 全选/全不选事件
                checkbox.addEventListener('change', (e) => {
                    const isChecked = e.target.checked;
                    const checkboxes = document.querySelectorAll('tbody .row-checkbox');

                    checkboxes.forEach(cb => {
                        cb.checked = isChecked;
                    });

                    // 更新选中行
                    this.updateSelectedRows();
                });

                th.appendChild(checkbox);

                // 添加列宽调整手柄（复选框列也可以调整宽度）
                const resizeHandle = document.createElement('div');
                resizeHandle.className = 'resize-handle';
                th.appendChild(resizeHandle);

                headerRow.appendChild(th);
            } else if (column.visible !== false) {
                // 普通列，但只渲染可见的列
                const th = document.createElement('th');
                th.textContent = column.title || '';
                th.style.width = column.width + 'px';
                th.style.textAlign = column.align || 'left';

                // 如果支持排序
                if (column.sortable) {
                    th.classList.add('sortable');
                    th.dataset.field = column.field;

                    // 添加排序图标
                    const sortIcon = document.createElement('span');
                    sortIcon.className = 'sort-icon';
                    sortIcon.innerHTML = '↕';
                    th.appendChild(sortIcon);

                    // 点击表头排序
                    th.addEventListener('click', () => {
                        this.handleSort(column.field);
                    });
                }

                // 添加列宽调整手柄（最后一列不添加）
                const resizeHandle = document.createElement('div');
                resizeHandle.className = 'resize-handle';
                th.appendChild(resizeHandle);

                headerRow.appendChild(th);
            }
        });

        thead.appendChild(headerRow);

        // 初始化列宽调整功能
        this.initColumnResize();
    }

    /**
     * 初始化列宽调整功能
     */
    initColumnResize() {
        const table = document.querySelector('.table');
        const ths = table.querySelectorAll('th');
        const resizeHandles = table.querySelectorAll('.resize-handle');

        // 保存这些函数的引用，以便以后能够移除它们
        this.onMouseMove = this.onMouseMove || this.createMouseMoveHandler();
        this.onMouseUp = this.onMouseUp || this.createMouseUpHandler();

        // 移除任何可能存在的旧事件监听器
        document.removeEventListener('mousemove', this.onMouseMove);
        document.removeEventListener('mouseup', this.onMouseUp);

        // 重新添加事件监听器
        document.addEventListener('mousemove', this.onMouseMove);
        document.addEventListener('mouseup', this.onMouseUp);

        // 为每个调整手柄添加事件
        resizeHandles.forEach(handle => {
            // 移除可能存在的旧事件监听器以避免重复
            handle.removeEventListener('mousedown', this.handleMouseDown);

            // 添加鼠标按下事件监听器
            handle.addEventListener('mousedown', this.handleMouseDown = (e) => {
                this.isResizing = true;
                this.currentTh = handle.parentElement;
                this.startX = e.clientX;
                this.startWidth = this.currentTh.offsetWidth;

                // 添加活动状态样式
                handle.classList.add('active');

                // 创建调整指示线
                this.createResizeGuide(table, this.currentTh);

                // 防止文本选择
                document.body.style.userSelect = 'none';

                // 阻止事件冒泡，避免触发表头点击排序
                e.stopPropagation();
            });
        });
    }

    /**
     * 创建鼠标移动事件处理器
     * @returns {Function} 鼠标移动事件处理函数
     */
    createMouseMoveHandler() {
        return (e) => {
            if (!this.isResizing) return;

            // 计算新宽度：当前宽度 + 鼠标移动的距离
            const delta = e.clientX - this.startX;
            const newWidth = Math.max(30, this.startWidth + delta);

            // 更新调整指示线位置
            if (this.resizeGuide) {
                const tableRect = document.querySelector('.table').getBoundingClientRect();
                const thRect = this.currentTh.getBoundingClientRect();
                const left = thRect.right - tableRect.left + delta;
                this.resizeGuide.style.left = `${left}px`;
            }
        };
    }

    /**
     * 创建鼠标松开事件处理器
     * @returns {Function} 鼠标松开事件处理函数
     */
    createMouseUpHandler() {
        return () => {
            if (!this.isResizing) return;

            // 如果存在调整指示线，获取其位置并计算新宽度
            if (this.resizeGuide) {
                const tableRect = document.querySelector('.table').getBoundingClientRect();
                const thRect = this.currentTh.getBoundingClientRect();
                const guideLeft = parseInt(this.resizeGuide.style.left);
                const newWidth = guideLeft - (thRect.left - tableRect.left);

                // 设置列宽
                if (newWidth >= 30) {
                    this.currentTh.style.width = `${newWidth}px`;

                    // 保存列宽到配置
                    const ths = document.querySelectorAll('.table th');
                    const index = Array.from(ths).indexOf(this.currentTh);
                    if (index >= 0 && this.config.table.columns[index]) {
                        this.config.table.columns[index].width = newWidth;
                    }
                }

                // 移除调整指示线
                this.resizeGuide.remove();
                this.resizeGuide = null;
            }

            // 移除活动状态样式
            document.querySelectorAll('.resize-handle.active').forEach(handle => {
                handle.classList.remove('active');
            });

            // 重置状态
            this.isResizing = false;
            this.currentTh = null;

            // 恢复文本选择
            document.body.style.userSelect = '';
        };
    }

    /**
     * 创建列宽调整指示线
     * @param {HTMLElement} table 表格元素
     * @param {HTMLElement} th 表头单元格元素
     */
    createResizeGuide(table, th) {
        // 移除可能存在的旧调整指示线
        if (this.resizeGuide) {
            this.resizeGuide.remove();
        }

        // 创建新的调整指示线
        this.resizeGuide = document.createElement('div');
        this.resizeGuide.className = 'resize-guide';

        // 计算指示线的位置和高度
        const tableRect = table.getBoundingClientRect();
        const thRect = th.getBoundingClientRect();

        this.resizeGuide.style.height = `${tableRect.height}px`;
        this.resizeGuide.style.left = `${thRect.right - tableRect.left}px`;
        this.resizeGuide.style.top = '0';

        // 添加到表格容器
        const tableContainer = document.getElementById('dataTable');
        tableContainer.appendChild(this.resizeGuide);
    }

    executeColumnButton(button,btn) {
        // 根据按钮类型执行不同操作
        switch(button.operation) {
            case 'add':
                this.operation.add(button);
                return;
            case 'detail':
                this.operation.detail(button,btn.data);
                break;
            case 'edit':
                this.operation.edit(button,btn.data);
                return;
            case 'delete':
                dialog.confirm(
                    '确认操作',
                    '确定要删除当前记录吗？',
                    () => {
                        this.sendRequest(button.api.url + btn.data.id, button.api.method,  btn.data)
                            .then(response => {
                                this.loadData(); // 重新加载数据
                            }).catch(error => {
                            dialog.error('失败: ' + error.message);
                        });
                    }
                );
                break;
            case 'export':
                const params = {
                    pageSize: this.pageSize,
                    page: this.currentPage,
                    searchCondition: this.searchParams
                };
                this.exportToExcel(button, btn,params);
                break;
            case 'import':
                this.importToExcel(button, btn);
                break;
            case 'refresh':
                this.loadData();
                break;
            default:
                this.defaultOperation(button.operation, button, btn);
        }
    }

    /**
     * 创建按钮
     * @param {HTMLElement} element 容器元素
     * @param {Array} buttons 按钮配置数组
     * @param {Object} value 按钮值
     * @param {string} align 对齐方式
     */
    createTlbButtons(element, buttons, value, align) {
        // 清空现有内容
        element.innerHTML = '';

        // 创建操作区域容器
        const container = document.createElement('div');
        container.className = 'operation-column';
        container.style.justifyContent = align || 'left';
        element.appendChild(container);

        // 根据配置添加按钮
        buttons.forEach(button => {
            const btn = document.createElement('button');
            btn.className = 'btn primary-btn';
            const icon = button.icon || '';
            btn.innerHTML = `${icon} ${button.text}`;
            btn.dataset.url = button.url;
            btn.dataset.method = button.method;
            btn.data = value;

            btn.addEventListener('click', (e) => {
                // 按照按钮配置执行对应的操作
                this.executeColumnButton(button, btn);
            });

            container.appendChild(btn);
        });

        // 设置对齐方式
        element.style.justifyContent = align || 'left';
    }
    /**
     * 渲染表格数据
     */
    renderTableData() {
        const tbody = document.getElementById('tableBody');
        const columns = this.config.table.columns || [];

        // 清空表格数据
        tbody.innerHTML = '';

        // 如果没有数据
        if (this.tableData.length === 0) {
            const row = document.createElement('tr');
            const cell = document.createElement('td');
            cell.colSpan = columns.filter(col => col.visible !== false).length;
            cell.textContent = '暂无数据';
            cell.style.textAlign = 'center';
            row.appendChild(cell);
            tbody.appendChild(row);
            return;
        }

        // 渲染数据行
        this.tableData.forEach((rowData, rowIndex) => {
            const row = document.createElement('tr');

            // 渲染单元格
            columns.forEach(column => {
                if (column.checkbox) {
                    // 复选框列
                    const cell = document.createElement('td');
                    const checkboxContainer = document.createElement('div');
                    checkboxContainer.className = 'checkbox-container';

                    const checkbox = document.createElement('input');
                    checkbox.type = 'checkbox';
                    checkbox.className = 'row-checkbox';
                    checkbox.dataset.rowIndex = rowIndex;

                    checkbox.addEventListener('change', () => {
                        this.updateSelectedRows();
                    });

                    checkboxContainer.appendChild(checkbox);
                    cell.appendChild(checkboxContainer);
                    row.appendChild(cell);
                } else if (column.visible !== false) {
                    // 普通列，但只渲染可见的列
                    const cell = document.createElement('td');
                    cell.style.textAlign = column.align || 'left';
                    if(!column.type){
                        // 获取单元格值
                        let value = rowData[column.field];
                        // 如果有格式化函数
                        if (typeof column.formatter === 'function') {
                            value = column.formatter(value, rowData, rowIndex);
                        }
                        cell.innerHTML = value !== undefined ? value : '';
                    }else if(column.type==='button'){
                        this.createTlbButtons(cell, column.buttons, rowData, column.align);
                    }
                    row.appendChild(cell);
                }
            });

            tbody.appendChild(row);
        });
    }

    /**
     * 加载表格数据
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

        // 获取请求配置
        const requestConfig = this.config.table.requst || {};
        const url = requestConfig.url;
        const method = requestConfig.method || 'GET';

        // 请求参数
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

        // 执行请求前的回调
        if (typeof requestConfig.before === 'function') {
            const beforeResult = requestConfig.before(params);
            if (beforeResult === false) return;
        }

        // 发送请求
        this.sendRequest(url, method, params).then(response => {
            // 更新表格数据
            this.tableData = response.data.list || [];
            this.totalRecords = response.data.total || 0;

            // 渲染表格数据
            this.renderTableData();

            // 更新分页信息
            this.updatePagination();

            // 请求成功回调
            if (typeof requestConfig.success === 'function') {
                requestConfig.success(response);
            }
        }).catch(error => {
            console.error('加载数据失败', error);

            // 显示错误信息
            this.showError(error.message || '加载数据失败');

            // 请求失败回调
            if (typeof requestConfig.error === 'function') {
                requestConfig.error(error);
            }
        }).finally(() => {
            // 隐藏加载中状态
            this.hideLoading();

            // 请求完成回调
            if (typeof requestConfig.complete === 'function') {
                requestConfig.complete();
            }
        });
    }

    /**
     * 显示加载中状态
     */
    showLoading() {
        const tableContainer = document.getElementById('dataTable');

        // 移除可能存在的旧加载指示器
        this.hideLoading();

        // 创建加载指示器
        const loadingIndicator = document.createElement('div');
        loadingIndicator.className = 'loading-indicator';

        // 创建加载文本容器
        const loadingText = document.createElement('div');
        loadingText.textContent = '数据加载中...';

        loadingIndicator.appendChild(loadingText);

        // 将相对定位应用于表格容器
        tableContainer.style.position = 'relative';
        tableContainer.style.minHeight = '200px'; // 确保有足够的空间显示加载指示器

        // 添加加载指示器
        tableContainer.appendChild(loadingIndicator);

        // 获取表头高度并调整加载指示器位置
        const thead = tableContainer.querySelector('thead');
        if (thead) {
            const theadHeight = thead.offsetHeight;
            loadingIndicator.style.top = theadHeight + 'px';
        }
    }

    /**
     * 隐藏加载中状态
     */
    hideLoading() {
        const loadingIndicator = document.querySelector('.loading-indicator');
        if (loadingIndicator) {
            loadingIndicator.remove();
        }
    }

    /**
     * 显示错误信息
     * @param {string} message 错误信息
     */
    showError(message) {
        const tbody = document.getElementById('tableBody');
        const columns = this.config.table.columns || [];

        // 清空表格数据
        tbody.innerHTML = '';

        // 创建错误信息行
        const row = document.createElement('tr');
        const cell = document.createElement('td');
        cell.colSpan = columns.filter(col => col.visible !== false).length;
        cell.textContent = message || '加载数据时出错';
        cell.style.textAlign = 'center';
        cell.style.color = 'red';
        row.appendChild(cell);
        tbody.appendChild(row);
    }

    /**
     * 处理排序
     * @param {string} field 排序字段
     */
    handleSort(field) {
        // 如果点击的是当前排序字段，切换排序顺序
        if (field === this.sortField) {
            this.sortOrder = this.sortOrder === 'asc' ? 'desc' : 'asc';
        } else {
            this.sortField = field;
            this.sortOrder = 'asc';
        }

        // 更新表头排序图标
        const headers = document.querySelectorAll('#dataTable th.sortable');
        headers.forEach(header => {
            const sortIcon = header.querySelector('.sort-icon');
            if (header.dataset.field === this.sortField) {
                sortIcon.innerHTML = this.sortOrder === 'asc' ? '↑' : '↓';
                header.classList.add('sorted');
            } else {
                sortIcon.innerHTML = '↕';
                header.classList.remove('sorted');
            }
        });

        // 重新加载数据
        this.loadData();
    }

    /**
     * 更新选中行
     */
    updateSelectedRows() {
        const checkboxes = document.querySelectorAll('#dataTable .row-checkbox:checked');
        this.selectedRows = [];

        checkboxes.forEach(checkbox => {
            const rowIndex = parseInt(checkbox.dataset.rowIndex);
            if (!isNaN(rowIndex) && this.tableData[rowIndex]) {
                this.selectedRows.push(this.tableData[rowIndex]);
            }
        });

        // 更新全选框状态
        const totalCheckboxes = document.querySelectorAll('#dataTable .row-checkbox').length;
        const selectAllCheckbox = document.querySelector('#dataTable .select-all-checkbox');

        if (checkboxes.length === 0) {
            selectAllCheckbox.checked = false;
            selectAllCheckbox.indeterminate = false;
        } else if (checkboxes.length === totalCheckboxes) {
            selectAllCheckbox.checked = true;
            selectAllCheckbox.indeterminate = false;
        } else {
            selectAllCheckbox.checked = false;
            selectAllCheckbox.indeterminate = true;
        }
    }

    /**
     * 获取选中行数据
     * @returns {Array} 选中行数据数组
     */
    getSelectedRows() {
        return this.selectedRows;
    }
} 