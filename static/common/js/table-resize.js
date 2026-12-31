/**
 * 表格列宽调整功能
 * 支持拖拽调整列宽、保存设置、双击重置等功能
 */



class TableColumnResize {
    constructor() {
        this.isResizing = false;
        this.currentHeader = null;
        this.startX = 0;
        this.startWidth = 0;
        this.resizeLine = null;
        this.minWidth = 80; // 最小宽度
        this.maxWidth = 4000; // 最大宽度

        // 绑定方法的this上下文
        this.handleMouseMove = this.handleMouseMove.bind(this);
        this.handleMouseUp = this.handleMouseUp.bind(this);
        this.preventSelection = this.preventSelection.bind(this);
    }

    /**
     * 初始化表格列宽调整功能
     * @param {string} tableSelector - 表格选择器，默认为 '.table-compact'
     */
    init(tableSelector = '.table-compact') {
        document.addEventListener('DOMContentLoaded', () => {
            this.initColumnResize(tableSelector);
        });
    }

    /**
     * 初始化列宽调整功能
     * @param {string} tableSelector - 表格选择器
     */
    initColumnResize(tableSelector) {
        const tables = document.querySelectorAll(tableSelector);

        tables.forEach(table => {
            this.setupTable(table);
        });
    }

    /**
     * 设置单个表格的列宽调整功能
     * @param {HTMLTableElement} table - 表格元素
     */
    setupTable(table) {
        const headers = table.querySelectorAll('th');

        headers.forEach((header, index) => {
            // 跳过最后一列，避免布局问题
            if (index === headers.length - 1) return;

            this.setupColumnHandle(header, table);
        });

        // 恢复之前保存的列宽
        this.restoreColumnWidths(table);

        // 设置双击重置功能
        this.setupDoubleClickReset(table);
    }

    /**
     * 为列设置调整手柄
     * @param {HTMLElement} header - 表头元素
     * @param {HTMLTableElement} table - 表格元素
     */
    setupColumnHandle(header, table) {
        // 创建调整手柄
        const handle = document.createElement('div');
        handle.className = 'resize-handle';
        header.appendChild(handle);

        // 鼠标按下事件
        handle.addEventListener('mousedown', (e) => {
            this.startResize(e, header, table);
        });
    }

    /**
     * 开始调整列宽
     * @param {MouseEvent} e - 鼠标事件
     * @param {HTMLElement} header - 表头元素
     * @param {HTMLTableElement} table - 表格元素
     */
    startResize(e, header, table) {
        e.preventDefault();
        e.stopPropagation();

        // 检查初始鼠标位置是否在有效范围内
        const initialX = e.pageX;
        const headerRect = header.getBoundingClientRect();
        const tableRect = table.getBoundingClientRect();

        // 确保鼠标位置在表格范围内
        if (initialX < tableRect.left || initialX > tableRect.right) {
            console.warn('鼠标位置超出表格范围，取消调整操作');
            return;
        }

        this.isResizing = true;
        this.currentHeader = header;
        this.currentTable = table;
        this.startX = initialX;
        this.startWidth = header.offsetWidth;

        // 计算并限制初始辅助线位置
        let lineX = initialX;
        const maxLeftBound = headerRect.left + this.minWidth;
        const maxRightBound = Math.min(headerRect.left + this.maxWidth, tableRect.right);

        // 确保辅助线位置在有效范围内
        if (lineX < maxLeftBound) {
            lineX = maxLeftBound;
        } else if (lineX > maxRightBound) {
            lineX = maxRightBound;
        }

        // 添加样式类
        const handle = header.querySelector('.resize-handle');
        handle.classList.add('active');
        document.body.classList.add('resizing');

        // 创建拖拽辅助线，使用经过范围检测的位置
        this.createResizeLine(lineX);

        // 添加事件监听器
        document.addEventListener('selectstart', this.preventSelection);
        document.addEventListener('mousemove', this.handleMouseMove);
        document.addEventListener('mouseup', this.handleMouseUp);
    }

    /**
     * 创建拖拽辅助线
     * @param {number} x - X坐标
     */
    createResizeLine(x) {
        this.resizeLine = document.createElement('div');
        this.resizeLine.className = 'resize-line';
        this.resizeLine.style.left = x + 'px';

        // 设置辅助线高度与表格一致
        if (this.currentTable) {
            const tableRect = this.currentTable.getBoundingClientRect();
            this.resizeLine.style.top = tableRect.top + 'px';
            this.resizeLine.style.height = tableRect.height + 'px';
        }

        document.body.appendChild(this.resizeLine);
    }

    /**
     * 移除拖拽辅助线
     */
    removeResizeLine() {
        if (this.resizeLine) {
            document.body.removeChild(this.resizeLine);
            this.resizeLine = null;
        }
    }

    /**
     * 阻止文本选择
     * @param {Event} e - 事件对象
     */
    preventSelection(e) {
        e.preventDefault();
    }

    /**
     * 处理鼠标移动事件，实现列宽调整的核心逻辑
     * 该方法在拖拽过程中持续触发，负责计算新的列宽并更新视觉反馈
     * @param {MouseEvent} e - 鼠标移动事件对象，包含当前鼠标位置信息
     */
    handleMouseMove(e) {
        // 安全检查：如果当前不在调整状态或没有选中的表头，直接返回
        // 这防止了在非拖拽状态下意外触发调整逻辑
        if (!this.isResizing || !this.currentHeader) return;

        // 阻止默认行为，防止文本选择、页面滚动等干扰操作
        e.preventDefault();

        // 计算鼠标移动的水平距离（相对于开始拖拽时的位置）
        // deltaX 为正值表示向右移动，为负值表示向左移动
        const deltaX = e.pageX - this.startX;

        // 基于初始宽度和鼠标移动距离计算新的列宽度
        // 新宽度 = 原始宽度 + 鼠标移动距离
        const newWidth = this.startWidth + deltaX;

        // 获取当前表头的位置信息，用于计算辅助线的正确位置
        const headerRect = this.currentHeader.getBoundingClientRect();
        const headerLeft = headerRect.left + window.pageXOffset; // 表头左边界的绝对位置

        // 限制新宽度在允许的范围内
        const clampedWidth = Math.max(this.minWidth, Math.min(newWidth, this.maxWidth));

        // 计算辅助线的正确位置：表头左边界 + 限制后的宽度
        const lineX = headerLeft + clampedWidth;

        // 更新拖拽辅助线的位置，提供实时的视觉反馈
        if (this.resizeLine) {
            this.resizeLine.style.left = lineX + 'px';
        }
        this.updateColumnWidth(this.currentHeader, clampedWidth);
    }

    /**
     * 更新列宽
     * @param {HTMLElement} header - 表头元素
     * @param {number} width - 新宽度
     */
    updateColumnWidth(header, width) {
        // 实时更新列宽
        header.style.width = width + 'px';
        header.style.minWidth = width + 'px';
        header.style.maxWidth = width + 'px';

        // 同时更新对应的td宽度
        const headerIndex = Array.from(header.parentNode.children).indexOf(header);
        const tbody = this.currentTable.querySelector('tbody');
        if (tbody) {
            const rows = tbody.querySelectorAll('tr');
            rows.forEach(row => {
                const cell = row.children[headerIndex];
                if (cell) {
                    cell.style.width = width + 'px';
                    cell.style.minWidth = width + 'px';
                    cell.style.maxWidth = width + 'px';
                }
            });
        }
    }

    /**
     * 鼠标释放处理
     * @param {MouseEvent} e - 鼠标事件
     */
    handleMouseUp(e) {
        if (!this.isResizing) return;

        this.isResizing = false;

        // 清理状态
        if (this.currentHeader) {
            const handle = this.currentHeader.querySelector('.resize-handle');
            if (handle) {
                handle.classList.remove('active');
            }
            this.currentHeader = null;
        }

        // 移除样式类和辅助线
        document.body.classList.remove('resizing');
        this.removeResizeLine();

        // 移除事件监听器
        document.removeEventListener('selectstart', this.preventSelection);
        document.removeEventListener('mousemove', this.handleMouseMove);
        document.removeEventListener('mouseup', this.handleMouseUp);

        // 保存列宽到本地存储
        if (this.currentTable) {
            this.saveColumnWidths(this.currentTable);
            this.currentTable = null;
        }
    }

    /**
     * 保存列宽到本地存储
     * @param {HTMLTableElement} table - 表格元素
     */
    saveColumnWidths(table) {
        try {
            const tableId = table.getAttribute('data-table-id') || 'default-table';
            const widths = [];
            const headers = table.querySelectorAll('th');

            headers.forEach(header => {
                widths.push(header.offsetWidth);
            });

            localStorage.setItem(`table-widths-${tableId}`, JSON.stringify(widths));
        } catch (e) {
            console.warn('无法保存列宽设置:', e);
        }
    }

    /**
     * 恢复列宽
     * @param {HTMLTableElement} table - 表格元素
     */
    restoreColumnWidths(table) {
        try {
            const tableId = table.getAttribute('data-table-id') || 'default-table';
            const savedWidths = localStorage.getItem(`table-widths-${tableId}`);

            if (savedWidths) {
                const widths = JSON.parse(savedWidths);
                const headers = table.querySelectorAll('th');
                const tbody = table.querySelector('tbody');

                headers.forEach((header, index) => {
                    if (widths[index]) {
                        const width = widths[index];
                        // 直接设置宽度，不调用 updateColumnWidth 方法
                        header.style.width = width + 'px';
                        header.style.minWidth = width + 'px';
                        header.style.maxWidth = width + 'px';

                        // 同时更新对应的td宽度
                        if (tbody) {
                            const rows = tbody.querySelectorAll('tr');
                            rows.forEach(row => {
                                const cell = row.children[index];
                                if (cell) {
                                    cell.style.width = width + 'px';
                                    cell.style.minWidth = width + 'px';
                                    cell.style.maxWidth = width + 'px';
                                }
                            });
                        }
                    }
                });
            }
        } catch (e) {
            console.warn('无法恢复列宽设置:', e);
        }
    }

    /**
     * 设置双击重置功能
     * @param {HTMLTableElement} table - 表格元素
     */
    setupDoubleClickReset(table) {
        const headers = table.querySelectorAll('th');

        headers.forEach(header => {
            const handle = header.querySelector('.resize-handle');
            if (handle) {
                handle.addEventListener('dblclick', (e) => {
                    this.resetColumnWidth(e, header, table);
                });
            }
        });
    }

    /**
     * 重置列宽
     * @param {Event} e - 事件对象
     * @param {HTMLElement} header - 表头元素
     * @param {HTMLTableElement} table - 表格元素
     */
    resetColumnWidth(e, header, table) {
        e.preventDefault();
        e.stopPropagation();

        // 重置为自动宽度
        header.style.width = 'auto';
        header.style.minWidth = 'auto';
        header.style.maxWidth = 'auto';

        // 重置对应的td宽度
        const headerIndex = Array.from(header.parentNode.children).indexOf(header);
        const tbody = table.querySelector('tbody');
        if (tbody) {
            const rows = tbody.querySelectorAll('tr');
            rows.forEach(row => {
                const cell = row.children[headerIndex];
                if (cell) {
                    cell.style.width = 'auto';
                    cell.style.minWidth = 'auto';
                    cell.style.maxWidth = 'auto';
                }
            });
        }

        // 保存重置后的状态
        this.saveColumnWidths(table);
    }

    /**
     * 清除所有列宽设置
     * @param {HTMLTableElement} table - 表格元素
     */
    clearColumnWidths(table) {
        try {
            const tableId = table.getAttribute('data-table-id') || 'default-table';
            localStorage.removeItem(`table-widths-${tableId}`);

            // 重置所有列宽
            const headers = table.querySelectorAll('th');
            headers.forEach(header => {
                header.style.width = 'auto';
                header.style.minWidth = 'auto';
                header.style.maxWidth = 'auto';
            });

            const tbody = table.querySelector('tbody');
            if (tbody) {
                const rows = tbody.querySelectorAll('tr');
                rows.forEach(row => {
                    Array.from(row.children).forEach(cell => {
                        cell.style.width = 'auto';
                        cell.style.minWidth = 'auto';
                        cell.style.maxWidth = 'auto';
                    });
                });
            }
        } catch (e) {
            console.warn('无法清除列宽设置:', e);
        }
    }
}

// 创建全局实例
const tableColumnResize = new TableColumnResize();

// 自动初始化
tableColumnResize.init();

// 导出用于手动控制
if (typeof window !== 'undefined') {
    window.TableColumnResize = TableColumnResize;
    window.tableColumnResize = tableColumnResize; // 导出实例以便在其他地方调用
}