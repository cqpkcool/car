/**
 * 7、分割面板管理器类
 * 继承自EventManager，实现分割面板相关功能
 */
class SplitterManager extends EventManager {
    constructor(config) {
        super(config);
        this.splitterState = {
            isDragging: false,
            startX: 0,
            startY: 0,
            startWidth: 0,
            startHeight: 0
        };
    }

    /**
     * 7. 初始化分隔线拖拽功能
     */
    initSplitter() {
        const splitter = document.querySelector('.splitter');
        if(!this.config.searchConfig){
            if(splitter){
                splitter.remove();
            }
            return;
        }
        const tableArea = document.querySelector('.table-area');
        const searchArea = document.querySelector('.search-area');
        const toggleBtn = document.querySelector('.splitter-toggle');

        let isResizing = false;
        let startX = 0;
        let startWidth = 0;
        let isCollapsed = true; // 初始状态为收缩
        let lastWidth = 300; // 存储收缩前的宽度

        // 在DOM加载完成后启用平滑过渡效果
        setTimeout(() => {
            searchArea.style.transition = 'width 0.3s, opacity 0.3s, visibility 0.3s';
        }, 300);

        // 切换收缩/展开状态
        toggleBtn.addEventListener('click', (e) => {
            e.stopPropagation(); // 阻止事件冒泡，避免触发分隔线的拖动功能
            isCollapsed = !isCollapsed;

            if (isCollapsed) {
                // 收缩
                lastWidth = searchArea.offsetWidth || lastWidth; // 记住当前宽度
                searchArea.classList.add('collapsed');
                toggleBtn.innerHTML = '‹'; // 改变箭头方向
                toggleBtn.title = "展开查询面板";
            } else {
                // 展开
                searchArea.classList.remove('collapsed');
                searchArea.style.width = `${lastWidth}px`;
                toggleBtn.innerHTML = '›'; // 恢复箭头方向
                toggleBtn.title = "收缩查询面板";
            }
        });

        splitter.addEventListener('mousedown', (e) => {
            // 如果点击的是切换按钮，不启动拖动
            if (e.target.classList.contains('splitter-toggle')) return;

            isResizing = true;
            startX = e.clientX;
            startWidth = searchArea.offsetWidth;

            document.addEventListener('mousemove', onMouseMove);
            document.addEventListener('mouseup', onMouseUp);

            // 添加鼠标样式
            document.body.style.cursor = 'col-resize';
            document.body.style.userSelect = 'none';
        });

        function onMouseMove(e) {
            if (!isResizing) return;

            const deltaX = startX - e.clientX;
            const newWidth = Math.max(200, Math.min(500, startWidth + deltaX));

            // 如果在收缩状态下调整宽度，则自动展开
            if (isCollapsed) {
                isCollapsed = false;
                searchArea.classList.remove('collapsed');
                toggleBtn.innerHTML = '›';
                toggleBtn.title = "收缩查询面板";
            }

            searchArea.style.width = `${newWidth}px`;
            lastWidth = newWidth; // 更新存储的宽度
        }

        function onMouseUp() {
            isResizing = false;
            document.removeEventListener('mousemove', onMouseMove);
            document.removeEventListener('mouseup', onMouseUp);

            // 恢复鼠标样式
            document.body.style.cursor = '';
            document.body.style.userSelect = '';
        }

        // 响应式处理
        const handleResize = () => {
            if (window.innerWidth <= 768) {
                // 移动设备上调整方向
                toggleBtn.innerHTML = isCollapsed ? '˄' : '˅';
            } else {
                // 桌面设备上的方向
                toggleBtn.innerHTML = isCollapsed ? '‹' : '›';
            }
        };

        // 初始化和窗口大小变化时调用
        handleResize();
        window.addEventListener('resize', handleResize);
    }
    /**
     * 初始化分割面板
     */
    // initSplitter() {
    //     // 初始化水平分割面板
    //     this.initHorizontalSplitter();
    //
    //     // 初始化垂直分割面板
    //     this.initVerticalSplitter();
    //
    //     // 初始化分割面板事件
    //     this.initSplitterEvents();
    // }

    /**
     * 初始化水平分割面板
     */
    initHorizontalSplitter() {
        const searchForm = document.querySelector('.search-form');
        const dataTable = document.getElementById('dataTable');
        
        if (!searchForm || !dataTable) return;
        
        // 创建水平分割条
        const horizontalSplitter = document.createElement('div');
        horizontalSplitter.className = 'splitter horizontal-splitter';
        horizontalSplitter.dataset.type = 'horizontal';
        
        // 将分割条插入到搜索表单和数据表格之间
        searchForm.parentNode.insertBefore(horizontalSplitter, dataTable);
        
        // 设置初始高度
        const searchFormHeight = searchForm.offsetHeight;
        const minHeight = 100; // 最小高度
        
        // 保存初始高度到配置
        if (!this.config.splitter) {
            this.config.splitter = {};
        }
        if (!this.config.splitter.horizontal) {
            this.config.splitter.horizontal = {
                height: searchFormHeight,
                minHeight: minHeight
            };
        }
        
        // 应用保存的高度
        searchForm.style.height = `${this.config.splitter.horizontal.height}px`;
    }

    /**
     * 初始化垂直分割面板
     */
    initVerticalSplitter() {
        const mainContainer = document.querySelector('.main-container');
        
        if (!mainContainer) return;
        
        // 创建垂直分割条
        const verticalSplitter = document.createElement('div');
        verticalSplitter.className = 'splitter vertical-splitter';
        verticalSplitter.dataset.type = 'vertical';
        
        // 将分割条插入到主容器中
        mainContainer.appendChild(verticalSplitter);
        
        // 设置初始宽度
        const mainContainerWidth = mainContainer.offsetWidth;
        const minWidth = 200; // 最小宽度
        
        // 保存初始宽度到配置
        if (!this.config.splitter) {
            this.config.splitter = {};
        }
        if (!this.config.splitter.vertical) {
            this.config.splitter.vertical = {
                width: mainContainerWidth / 2,
                minWidth: minWidth
            };
        }
        
        // 应用保存的宽度
        const leftPanel = document.querySelector('.left-panel');
        if (leftPanel) {
            leftPanel.style.width = `${this.config.splitter.vertical.width}px`;
        }
    }

    /**
     * 初始化分割面板事件
     */
    initSplitterEvents() {
        const splitters = document.querySelectorAll('.splitter');
        
        splitters.forEach(splitter => {
            // 鼠标按下事件
            splitter.addEventListener('mousedown', (e) => {
                this.handleSplitterMouseDown(e, splitter);
            });
        });
        
        // 鼠标移动事件
        document.addEventListener('mousemove', (e) => {
            this.handleSplitterMouseMove(e);
        });
        
        // 鼠标松开事件
        document.addEventListener('mouseup', () => {
            this.handleSplitterMouseUp();
        });
    }

    /**
     * 处理分割条鼠标按下事件
     * @param {Event} e 事件对象
     * @param {HTMLElement} splitter 分割条元素
     */
    handleSplitterMouseDown(e, splitter) {
        this.splitterState.isDragging = true;
        this.splitterState.currentSplitter = splitter;
        
        const type = splitter.dataset.type;
        
        if (type === 'horizontal') {
            const searchForm = document.querySelector('.search-form');
            this.splitterState.startY = e.clientY;
            this.splitterState.startHeight = searchForm.offsetHeight;
        } else if (type === 'vertical') {
            const leftPanel = document.querySelector('.left-panel');
            this.splitterState.startX = e.clientX;
            this.splitterState.startWidth = leftPanel.offsetWidth;
        }
        
        // 添加拖动样式
        document.body.style.cursor = type === 'horizontal' ? 'row-resize' : 'col-resize';
        splitter.classList.add('dragging');
        
        // 阻止默认事件
        e.preventDefault();
    }

    /**
     * 处理分割条鼠标移动事件
     * @param {Event} e 事件对象
     */
    handleSplitterMouseMove(e) {
        if (!this.splitterState.isDragging) return;
        
        const splitter = this.splitterState.currentSplitter;
        const type = splitter.dataset.type;
        
        if (type === 'horizontal') {
            this.handleHorizontalSplitterMove(e);
        } else if (type === 'vertical') {
            this.handleVerticalSplitterMove(e);
        }
    }

    /**
     * 处理水平分割条移动
     * @param {Event} e 事件对象
     */
    handleHorizontalSplitterMove(e) {
        const searchForm = document.querySelector('.search-form');
        const minHeight = this.config.splitter.horizontal.minHeight;
        
        // 计算新高度
        const deltaY = e.clientY - this.splitterState.startY;
        let newHeight = this.splitterState.startHeight + deltaY;
        
        // 限制最小高度
        if (newHeight < minHeight) {
            newHeight = minHeight;
        }
        
        // 应用新高度
        searchForm.style.height = `${newHeight}px`;
    }

    /**
     * 处理垂直分割条移动
     * @param {Event} e 事件对象
     */
    handleVerticalSplitterMove(e) {
        const leftPanel = document.querySelector('.left-panel');
        const minWidth = this.config.splitter.vertical.minWidth;
        
        // 计算新宽度
        const deltaX = e.clientX - this.splitterState.startX;
        let newWidth = this.splitterState.startWidth + deltaX;
        
        // 限制最小宽度
        if (newWidth < minWidth) {
            newWidth = minWidth;
        }
        
        // 应用新宽度
        leftPanel.style.width = `${newWidth}px`;
    }

    /**
     * 处理分割条鼠标松开事件
     */
    handleSplitterMouseUp() {
        if (!this.splitterState.isDragging) return;
        
        const splitter = this.splitterState.currentSplitter;
        const type = splitter.dataset.type;
        
        // 保存新的尺寸到配置
        if (type === 'horizontal') {
            const searchForm = document.querySelector('.search-form');
            this.config.splitter.horizontal.height = searchForm.offsetHeight;
        } else if (type === 'vertical') {
            const leftPanel = document.querySelector('.left-panel');
            this.config.splitter.vertical.width = leftPanel.offsetWidth;
        }
        
        // 移除拖动样式
        document.body.style.cursor = '';
        splitter.classList.remove('dragging');
        
        // 重置状态
        this.splitterState.isDragging = false;
        this.splitterState.currentSplitter = null;
        
        // 触发自定义的分割面板调整回调
        if (typeof this.config.splitter.onResize === 'function') {
            this.config.splitter.onResize(type);
        }
    }
} 