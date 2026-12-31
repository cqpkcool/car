// 菜单管理模块

// 菜单管理类
class Menu {
    constructor() {
        console.log('初始化菜单管理类');
        // 初始化配置
        this.config = {
            apiUrls: {
                list: '/api/system/sysmenu/list',
                delete: '/api/system/sysmenu/delete',
                tree: '/api/system/sysmenu/tree',
                alltree: '/api/system/sysmenu/alltree',
                add: '/view/system/sysmenu/add',
                edit: '/view/system/sysmenu/edit'
            },
            defaultPageSize: 100
        };
        
        // 打印路径信息，方便调试
        console.log('菜单管理路径配置:', this.config.apiUrls);

        // 分页相关
        this.pagination = {
            currentPage: 1,
            pageSize: 100,
            totalPages: 0,
            totalRecords: 0
        };

        // 搜索参数
        this.searchParams = {
            name: '',
            path: '',
            component: '',
            status: ''
        };
        
        // 检查URL参数是否指定了需要展开的菜单ID
        const urlParams = new URLSearchParams(window.location.search);
        const expandId = urlParams.get('expand');
        if (expandId) {
            window.expandAfterRefresh = expandId;
            console.log('从URL参数获取需要展开的菜单ID:', expandId);
        }
        // 检查是否有上次编辑的菜单ID
        else if (window.lastEditedMenuId) {
            window.expandAfterRefresh = window.lastEditedMenuId;
            console.log('从上次编辑记录获取需要展开的菜单ID:', window.lastEditedMenuId);
            // 使用后清除
            window.lastEditedMenuId = null;
        }
        
        // 添加高亮样式
        this.addHighlightStyle();

        // 初始化DOM元素引用
        this.initElements();
        
        // 绑定事件处理器
        this.bindEvents();

        // 初始化加载
        this.loadMenuList();
    }

    /**
     * 初始化DOM元素引用
     */
    initElements() {
        this.elements = {
            tableBody: document.getElementById('menuTableBody'),
            tableContainer: document.querySelector('.table-container'),
            loadingSpinner: document.querySelector('.loading-spinner'),
            pageInput: document.getElementById('pageInput'),
            pageSizeSelect: document.getElementById('pageSize'),
            totalRecords: document.getElementById('totalRecords'),
            totalPages: document.getElementById('totalPages'),
            searchBtn: document.getElementById('searchBtn'),
            resetSearchBtn: document.getElementById('resetSearchBtn'),
            addMenuBtn: document.getElementById('addMenuBtn'),
            prevPageBtn: document.getElementById('prevPageBtn'),
            nextPageBtn: document.getElementById('nextPageBtn'),
            goToPageBtn: document.getElementById('goToPageBtn')
        };
        
        console.log('DOM元素引用:', {
            tableBody: !!this.elements.tableBody,
            addMenuBtn: !!this.elements.addMenuBtn,
            searchBtn: !!this.elements.searchBtn
        });
    }

    /**
     * 绑定事件处理器
     */
    bindEvents() {
        console.log('绑定事件处理器');
        
        // 直接为新增菜单按钮绑定事件
        const addMenuBtn = document.getElementById('addMenuBtn');
        if (addMenuBtn) {
            console.log('找到新增菜单按钮，绑定点击事件');
            addMenuBtn.onclick = () => {
                console.log('点击了新增菜单按钮');
                this.addMenu();
            };
        } else {
            console.error('未找到新增菜单按钮元素');
        }
        
        // 搜索相关事件
        if (this.elements.searchBtn) {
            console.log('绑定搜索按钮事件');
            this.elements.searchBtn.addEventListener('click', () => this.doSearch());
        } else {
            console.error('未找到搜索按钮元素');
        }
        
        if (this.elements.resetSearchBtn) {
            console.log('绑定重置按钮事件');
            this.elements.resetSearchBtn.addEventListener('click', () => this.resetSearch());
        } else {
            console.error('未找到重置按钮元素');
        }
        
        // 分页相关事件
        if (this.elements.pageSizeSelect) {
            this.elements.pageSizeSelect.addEventListener('change', () => this.changePageSize());
        }
        
        if (this.elements.prevPageBtn) {
            this.elements.prevPageBtn.addEventListener('click', () => this.goToPage('prev'));
        }
        
        if (this.elements.nextPageBtn) {
            this.elements.nextPageBtn.addEventListener('click', () => this.goToPage('next'));
        }
        
        if (this.elements.goToPageBtn) {
            this.elements.goToPageBtn.addEventListener('click', () => this.goToSpecificPage());
        }
        
        // 委托表格点击事件，处理编辑和删除操作
        if (this.elements.tableBody) {
            this.elements.tableBody.addEventListener('click', (event) => {
                const target = event.target;
                if (target.classList.contains('btn-edit')) {
                    const id = target.getAttribute('data-id');
                    if (id) {
                        this.editMenu(id);
                    }
                } else if (target.classList.contains('btn-delete')) {
                    const id = target.getAttribute('data-id');
                    if (id) {
                        this.deleteMenu(id);
                    }
                }
            });
        }
    }

    /**
     * 加载菜单列表
     */
    loadMenuList() {
        this.showLoading();
        
        // 保存当前需要展开的菜单ID，避免被异步操作覆盖
        const expandId = window.expandAfterRefresh;
        
        // 构建查询参数
        const queryParams = new URLSearchParams({
            name: this.searchParams.name || '',
            path: this.searchParams.path || '',
            component: this.searchParams.component || '',
            status: this.searchParams.status || ''
        }).toString();
        
        const url = this.config.apiUrls.list + (queryParams ? `?${queryParams}` : '');

        fetch(url)
            .then(response => response.json())
            .then(data => {
                this.hideLoading();
                if (data.code === 0) {
                    // 恢复需要展开的菜单ID
                    if (expandId) {
                        window.expandAfterRefresh = expandId;
                    }
                    
                    this.renderMenuTable(data.data);
                    // 更新分页信息
                    this.pagination.totalRecords = data.data.length;
                    this.pagination.totalPages = Math.ceil(this.pagination.totalRecords / this.pagination.pageSize);
                    this.updatePaginationUI();
                } else {
                    dialog.error('加载菜单列表失败：' + data.message);
                }
            })
            .catch(error => {
                this.hideLoading();
                console.error('Error:', error);
                dialog.error('加载菜单列表失败');
            });
    }

    /**
     * 渲染菜单表格
     */
    renderMenuTable(menuList) {
        const tbody = this.elements.tableBody;
        tbody.innerHTML = '';
        
        // 递归渲染菜单及其子菜单
        const renderMenuItem = (menu, level = 0) => {
            const tr = document.createElement('tr');
            tr.setAttribute('data-level', level);
            tr.setAttribute('data-menu-id', menu.id); // 添加菜单ID属性
            if (level > 0) {
                tr.setAttribute('data-parent', menu.parent_id);
                tr.style.display = 'none'; // 默认隐藏子菜单
            } else {
                // 确保顶级菜单显示
                tr.style.display = 'table-row';
            }
            
            // 计算缩进和前缀
            const indent = '&nbsp;'.repeat(level * 4); // 缩进空格
            const hasChildren = menu.children && menu.children.length > 0;
            // 添加展开/收缩图标，确保设置data-id属性和明确的cursor:pointer样式
            const toggleIcon = hasChildren ? 
                `<span class="toggle-icon" data-id="${menu.id}" data-menu-id="${menu.id}" style="cursor:pointer;user-select:none;">▶</span>` : 
                '<span class="toggle-icon" style="user-select:none;">&nbsp;&nbsp;</span>';
            
            tr.innerHTML = `
                <td>${indent}${toggleIcon} ${menu.name}</td>
                <td><i class="${menu.icon || '-'}"></i></td>
                <td>${menu.sort}</td>
                <td>${menu.permission || '-'}</td>
                <td>${menu.path || '-'}</td>
                <td>${menu.component || '-'}</td>
                <td>${this.getMenuTypeName(menu.type)}</td>
                <td>${menu.status === 1 ? '启用' : '禁用'}</td>
                <td>${menu.create_time || '-'}</td>
                <td>
                    <button class="btn-edit" data-id="${menu.id}">编辑</button>
                    <button class="btn-delete" data-id="${menu.id}" data-parent="${menu.parent_id || '0'}">删除</button>
                </td>
            `;
            
            // 为展开/收缩图标添加点击事件
            const toggleIconElement = tr.querySelector('.toggle-icon[data-id]');
            if (toggleIconElement) {
                // 使用更明确的点击事件处理
                toggleIconElement.onclick = (event) => {
                    this.toggleChildren(menu.id, event.target);
                    event.stopPropagation(); // 阻止事件冒泡
                    return false; // 阻止默认行为
                };
            }
            
            tbody.appendChild(tr);

            // 递归渲染子菜单
            if (hasChildren) {
                menu.children.forEach(child => {
                    renderMenuItem(child, level + 1);
                });
            }
        };

        // 开始渲染菜单树
        menuList.forEach(menu => {
            renderMenuItem(menu);
        });
        
        // 触发菜单数据加载完成事件
        setTimeout(() => {
            document.dispatchEvent(new CustomEvent('menuDataLoaded'));
            
            // 检查是否需要自动展开某个父级菜单
            if (window.expandAfterRefresh) {
                const parentId = window.expandAfterRefresh;
                
                // 递归展开所有父级菜单
                const expandParentMenus = (menuId) => {
                    // 找到当前菜单行
                    const menuRow = document.querySelector(`tr[data-menu-id="${menuId}"]`);
                    if (!menuRow) return;
                    
                    // 如果有父级，先展开父级
                    const parentMenuId = menuRow.getAttribute('data-parent');
                    if (parentMenuId && parentMenuId !== '0') {
                        expandParentMenus(parentMenuId);
                    }
                    
                    // 展开当前菜单
                    const toggleIcon = document.querySelector(`.toggle-icon[data-id="${menuId}"]`);
                    if (toggleIcon && toggleIcon.textContent === '▶') {
                        this.toggleChildren(menuId, toggleIcon);
                        // 确保图标显示为展开状态
                        toggleIcon.textContent = '▼';
                    }
                };
                
                // 开始递归展开
                expandParentMenus(parentId);
                
                // 滚动到目标菜单项
                const targetRow = document.querySelector(`tr[data-menu-id="${parentId}"]`);
                if (targetRow) {
                    setTimeout(() => {
                        targetRow.scrollIntoView({ behavior: 'smooth', block: 'center' });
                        // 高亮显示目标行
                        targetRow.classList.add('highlight-row');
                        setTimeout(() => {
                            targetRow.classList.remove('highlight-row');
                        }, 2000);
                    }, 300);
                }
                
                // 使用后清除，避免影响下次操作
                window.expandAfterRefresh = null;
            }
        }, 100);
    }

    /**
     * 切换子菜单的显示/隐藏状态
     */
    toggleChildren(parentId, iconElement) {
        // 确保参数有效
        if (!parentId || !iconElement) {
            return;
        }
        try {
            // 查找所有子菜单行
            const rows = document.querySelectorAll(`tr[data-parent="${parentId}"]`);
            // 判断当前状态
            const isExpanded = iconElement.textContent === '▼';
            // 检查是否有子菜单
            if (!rows.length) {
                return;
            }
            
            // 更新图标
            iconElement.textContent = isExpanded ? '▶' : '▼';
            // 切换子菜单显示状态
            rows.forEach(row => {
                // 明确设置表格行的显示状态
                const newDisplay = isExpanded ? 'none' : 'table-row';
                row.style.display = newDisplay;
                // 如果收起父节点，同时收起其所有子节点
                if (isExpanded) {
                    const childToggleIcon = row.querySelector('.toggle-icon[data-id]');
                    if (childToggleIcon && childToggleIcon.textContent === '▼') {
                        const childId = childToggleIcon.getAttribute('data-id');
                        console.log(`递归收起子菜单: ${childId}`);
                        this.toggleChildren(childId, childToggleIcon);
                    }
                }
            });
        } catch (error) {
            console.error('toggleChildren执行出错:', error);
        }
    }

    /**
     * 获取菜单类型名称
     */
    getMenuTypeName(type) {
        const types = {
            1: '目录',
            2: '菜单',
            3: '按钮'
        };
        return types[type] || '未知';
    }

    /**
     * 跳转到新增菜单页面
     */
    addMenu() {
        console.log('执行新增菜单方法，打开弹窗:', this.config.apiUrls.add);
        dialog.layer.open({
            type: 2,
            title: false,
            area: ['100%', '100%'],
            content: this.config.apiUrls.add
        });
    }

    /**
     * 跳转到编辑菜单页面
     */
    editMenu(id) {
        // 记录当前编辑的菜单ID，用于编辑后返回时自动定位
        window.lastEditedMenuId = id;
        
        dialog.layer.open({
            type: 2,
            title: false,
            area: ['100%', '100%'],
            content: `${this.config.apiUrls.edit}?id=${id}`
        });
    }

    /**
     * 删除菜单
     */
    async deleteMenu(id) {
        try {
            const confirmed = await dialog.confirm('确认要删除这个菜单吗？');
            if (!confirmed) {
                return;
            }
            
            // 获取删除按钮元素
            const deleteBtn = document.querySelector(`.btn-delete[data-id="${id}"]`);
            let parentId = null;
            
            // 从删除按钮的data-parent属性获取父级ID
            if (deleteBtn) {
                parentId = deleteBtn.getAttribute('data-parent');
                console.log('获取到待删除菜单的父级ID:', parentId);
            } else {
                // 备用方案：从菜单行获取父级ID
                const menuRow = document.querySelector(`tr[data-menu-id="${id}"]`);
                if (menuRow) {
                    parentId = menuRow.getAttribute('data-parent');
                    console.log('从菜单行获取到待删除菜单的父级ID:', parentId);
                }
            }
        
            fetch(`${this.config.apiUrls.delete}?id=${id}`, {
                method: 'DELETE'
            })
                .then(response => response.json())
                .then(data => {
                    if (data.code === 0) {
                        // 如果是非根节点菜单(有父级)，设置需要展开的父级菜单ID
                        if (parentId && parentId !== '0') {
                            window.expandAfterRefresh = parentId;
                            console.log('设置删除后需要展开的父级菜单ID:', parentId);
                        }
                        this.loadMenuList();
                    } else {
                        dialog.error('删除失败：' + data.message);
                    }
                })
                .catch(error => {
                    dialog.error('删除失败'+error.getError());
                });
        } catch (error) {
            console.error('Error:', error);
            if (error !== 'dialog_closed') {
                dialog.error('操作取消');
            }
        }
    }

    /**
     * 搜索菜单
     */
    doSearch() {
        this.searchParams = {
            name: document.getElementById('menuName').value.trim(),
            path: document.getElementById('menuPath').value.trim(),
            component: document.getElementById('menuComponent').value.trim(),
            status: document.getElementById('status').value
        };
        this.pagination.currentPage = 1;
        this.loadMenuList();
    }

    /**
     * 重置搜索
     */
    resetSearch() {
        document.getElementById('menuName').value = '';
        document.getElementById('menuPath').value = '';
        document.getElementById('menuComponent').value = '';
        document.getElementById('status').value = '';
        
        this.searchParams = {
            name: '',
            path: '',
            component: '',
            status: ''
        };
        
        this.pagination.currentPage = 1;
        this.loadMenuList();
    }

    /**
     * 显示加载中
     */
    showLoading() {
        if (this.elements.loadingSpinner) {
            this.elements.loadingSpinner.style.display = 'block';
        }
    }

    /**
     * 隐藏加载中
     */
    hideLoading() {
        if (this.elements.loadingSpinner) {
            this.elements.loadingSpinner.style.display = 'none';
        }
    }

    /**
     * 更新分页UI
     */
    updatePaginationUI() {
        if (this.elements.totalRecords) {
            this.elements.totalRecords.textContent = this.pagination.totalRecords;
        }
        if (this.elements.totalPages) {
            this.elements.totalPages.textContent = this.pagination.totalPages;
        }
        if (this.elements.pageInput) {
            this.elements.pageInput.max = this.pagination.totalPages;
            this.elements.pageInput.value = this.pagination.currentPage;
        }
    }

    /**
     * 切换页码
     */
    goToPage(direction) {
        if (direction === 'prev' && this.pagination.currentPage > 1) {
            this.pagination.currentPage--;
        } else if (direction === 'next' && this.pagination.currentPage < this.pagination.totalPages) {
            this.pagination.currentPage++;
        }
        this.loadMenuList();
    }

    /**
     * 跳转到指定页
     */
    goToSpecificPage() {
        const pageInput = this.elements.pageInput;
        let page = parseInt(pageInput.value);
        
        if (isNaN(page) || page < 1) {
            page = 1;
        } else if (page > this.pagination.totalPages) {
            page = this.pagination.totalPages;
        }
        
        pageInput.value = page;
        this.pagination.currentPage = page;
        this.loadMenuList();
    }

    /**
     * 修改每页显示数量
     */
    changePageSize() {
        this.pagination.pageSize = parseInt(this.elements.pageSizeSelect.value);
        this.pagination.currentPage = 1;
        this.loadMenuList();
    }

    /**
     * 添加高亮样式
     */
    addHighlightStyle() {
        // 创建样式元素
        const style = document.createElement('style');
        style.textContent = `
            @keyframes highlight-animation {
                0% { background-color: rgba(255, 255, 0, 0.1); }
                50% { background-color: rgba(255, 255, 0, 0.5); }
                100% { background-color: rgba(255, 255, 0, 0); }
            }
            
            .highlight-row {
                animation: highlight-animation 2s ease-in-out;
            }
        `;
        document.head.appendChild(style);
    }
}

// 确保DOM加载完成后再初始化
document.addEventListener('DOMContentLoaded', function() {
    console.log('DOM加载完成，初始化菜单管理实例');
    // 创建菜单管理实例并暴露给全局
    window.menu = new Menu();
    console.log('菜单管理实例已创建并暴露给全局:', !!window.menu);
}); 