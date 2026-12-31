/**
 * 6、事件管理器类
 * 继承自PaginationManager，实现事件处理相关功能
 */
class EventManager extends PaginationManager {
    constructor(config) {
        super(config);
    }

    /**
     * 初始化事件监听器
     */
    initEventListeners() {
        // 初始化搜索表单事件
        this.initSearchFormEvents();
        
        // 初始化表格事件
        this.initTableEvents();
        
        // 初始化操作按钮事件
        this.initOperationButtonEvents();
        
        // 初始化窗口大小变化事件
        this.initWindowResizeEvents();
    }

    /**
     * 初始化搜索表单事件
     */
    initSearchFormEvents() {
        const searchForm = document.getElementById('searchArea');
        if (!searchForm) return;

        // 搜索按钮点击事件
        document.getElementById('searchBtn').addEventListener('click', () => {
            this.search();
        });

        // 重置按钮点击事件
        document.getElementById('resetBtn').addEventListener('click', () => {
            this.resetSearch();
        });
        // 输入框回车事件
        const inputs = searchForm.querySelectorAll('input');
        inputs.forEach(input => {
            input.addEventListener('keypress', (e) => {
                if (e.key === 'Enter') {
                    e.preventDefault();
                    this.search();
                }
            });
        });
    }

    /**
     * 初始化表格事件
     */
    initTableEvents() {
        const table = document.querySelector('.table');
        if (!table) return;

        // 表格行点击事件
        table.addEventListener('click', (e) => {
            const row = e.target.closest('tr');
            if (!row) return;

            // 如果点击的是复选框，不触发行点击事件
            if (e.target.type === 'checkbox') return;

            // 获取行数据
            const rowIndex = Array.from(row.parentNode.children).indexOf(row);
            const rowData = this.tableData[rowIndex];

            // 触发行点击回调
            if (typeof this.config.table.onRowClick === 'function') {
                this.config.table.onRowClick(rowData, rowIndex);
            }
        });

        // 表格行双击事件
        table.addEventListener('dblclick', (e) => {
            const row = e.target.closest('tr');
            if (!row) return;

            // 如果点击的是复选框，不触发行双击事件
            if (e.target.type === 'checkbox') return;

            // 获取行数据
            const rowIndex = Array.from(row.parentNode.children).indexOf(row);
            const rowData = this.tableData[rowIndex];

            // 触发行双击回调
            if (typeof this.config.table.onRowDblClick === 'function') {
                this.config.table.onRowDblClick(rowData, rowIndex);
            }
        });
    }

    /**
     * 初始化操作按钮事件
     */
    initOperationButtonEvents() {
        const operationArea = document.getElementById('operationArea');
        if (!operationArea) return;

        // 为每个操作按钮添加点击事件
        const buttons = operationArea.querySelectorAll('button');
        buttons.forEach(button => {
            button.addEventListener('click', (e) => {
                const buttonConfig = this.config.operation.buttons.find(btn => btn.text === button.textContent);
                if (buttonConfig) {
                    this.executeButtonAction(buttonConfig, button);
                }
            });
        });
    }

    /**
     * 初始化窗口大小变化事件
     */
    initWindowResizeEvents() {
        // 防抖处理
        let resizeTimer = null;
        window.addEventListener('resize', () => {
            if (resizeTimer) {
                clearTimeout(resizeTimer);
            }
            resizeTimer = setTimeout(() => {
                // 更新表格布局
                this.updateTableLayout();
                
                // 更新分页布局
                this.updatePagination();
            }, 200);
        });
    }

    /**
     * 更新表格布局
     */
    updateTableLayout() {
        const table = document.querySelector('.table');
        if (!table) return;

        // 重新计算表格宽度
        const columns = this.config.table.columns || [];
        let totalWidth = 0;
        columns.forEach(column => {
            if (column.visible !== false) {
                totalWidth += column.width || 100;
            }
        });

        // 设置表格宽度
        if (totalWidth > 0) {
            table.style.width = totalWidth + 'px';
        } else {
            table.style.width = '100%';
        }

        // 触发自定义的表格布局更新回调
        if (typeof this.config.table.onLayoutUpdate === 'function') {
            this.config.table.onLayoutUpdate();
        }
    }
} 