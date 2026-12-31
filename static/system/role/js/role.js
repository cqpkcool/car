// 角色管理模块

// 角色管理类
class Role {
    constructor() {
        // 初始化配置
        this.config = {
            apiUrls: {
                list: '/api/system/sysroles/list',
                delete: '/api/system/sysroles/delete',
                add: '/view/system/sysroles/add',
                edit: '/view/system/sysroles/edit',
                assignMenu: '/view/system/sysroles/assignMenu'
            },
            defaultPageSize: 10
        };

        // 分页相关
        this.pagination = {
            currentPage: 1,
            pageSize: 10,
            totalPages: 0,
            totalRecords: 0
        };

        // 搜索参数
        this.searchParams = {
            roleName: '',
            roleCode: '',
            status: ''
        };
        
        // 添加高亮样式
        this.addHighlightStyle();

        // 初始化DOM元素引用
        this.initElements();
        
        // 绑定事件处理器
        this.bindEvents();

        // 初始化加载
        this.loadRoleList();
    }

    /**
     * 初始化DOM元素引用
     */
    initElements() {
        this.elements = {
            tableBody: document.getElementById('roleTableBody'),
            searchRoleName: document.getElementById('searchRoleName'),
            searchRoleCode: document.getElementById('searchRoleCode'),
            searchStatus: document.getElementById('searchStatus'),
            addRoleBtn: document.querySelector('.btn-add')
        };
    }

    /**
     * 绑定事件处理器
     */
    bindEvents() {
        // 为新增角色按钮绑定事件
        if (this.elements.addRoleBtn) {
            this.elements.addRoleBtn.onclick = () => {
                this.addRole();
            };
        }
        
        // 委托表格点击事件，处理编辑、分配权限和删除操作
        if (this.elements.tableBody) {
            this.elements.tableBody.addEventListener('click', (event) => {
                const target = event.target;
                if (target.classList.contains('btn-primary') && target.textContent === '编辑') {
                    const id = target.getAttribute('data-id');
                    if (id) {
                        event.preventDefault();
                        this.editRole(id);
                    }
                } else if (target.classList.contains('btn-primary') && target.textContent === '分配菜单权限') {
                    const id = target.getAttribute('data-id');
                    if (id) {
                        event.preventDefault();
                        this.assignPermissions(id);
                    }
                } else if (target.classList.contains('btn-danger')) {
                    const id = target.getAttribute('data-id');
                    if (id) {
                        event.preventDefault();
                        this.deleteRole(id);
                    }
                }
            });
        }
    }

    /**
     * 加载角色列表
     */
    loadRoleList(params = {}) {
        // 合并搜索参数
        const searchParams = { ...this.searchParams, ...params };
        
        // 构建查询参数
        const queryParams = new URLSearchParams({
            roleName: searchParams.roleName || '',
            roleCode: searchParams.roleCode || '',
            status: searchParams.status || ''
        }).toString();

        fetch(`${this.config.apiUrls.list}?${queryParams}`)
            .then(response => response.json())
            .then(data => {
                if (data.code === 0) {
                    this.renderRoleList(data.data.list || []);
                }else if(data.code===401){
                    if (window.parent !== window) {
                        // 通知父页面跳转到登录页
                        window.parent.postMessage({
                            type: 'AUTH_EXPIRED',
                            message: '登录已过期，请重新登录'
                        }, '*');
                    }
                } else {
                    dialog.error('加载角色列表失败：' + (data.message || '未知错误'));
                }
            })
            .catch(error => {
                dialog.error('加载角色列表失败：' + error.message);
            });
    }

    /**
     * 渲染角色列表
     */
    renderRoleList(roles) {
        const tbody = this.elements.tableBody;
        tbody.innerHTML = '';
        
        roles.forEach(role => {
            const tr = document.createElement('tr');
            tr.innerHTML = `
                <td>${role.role_name}</td>
                <td>${role.role_code}</td>
                <td>
                    <span class="status-tag ${role.status === 1 ? 'status-enabled' : 'status-disabled'}">
                        ${role.status === 1 ? '启用' : '禁用'}
                    </span>
                </td>
                <td>${this.formatDate(role.create_time)}</td>
                <td>
                    <button class="btn-primary" data-id="${role.id}">编辑</button>
                    <button class="btn-primary" data-id="${role.id}">分配菜单权限</button>
                    <button class="btn-danger" data-id="${role.id}">删除</button>
                </td>
            `;
            tbody.appendChild(tr);
        });
    }

    /**
     * 搜索角色
     */
    searchRoles() {
        this.searchParams = {
            roleName: this.elements.searchRoleName.value,
            roleCode: this.elements.searchRoleCode.value,
            status: this.elements.searchStatus.value
        };
        this.loadRoleList();
    }

    /**
     * 重置搜索
     */
    resetSearch() {
        this.elements.searchRoleName.value = '';
        this.elements.searchRoleCode.value = '';
        this.elements.searchStatus.value = '';
        
        this.searchParams = {
            roleName: '',
            roleCode: '',
            status: ''
        };
        
        this.loadRoleList();
    }

    /**
     * 跳转到新增角色页面
     */
    addRole() {
        dialog.layer.open({
            type: 2,
            title: false,
            area: ['100%', '100%'],
            content: this.config.apiUrls.add
        });
    }

    /**
     * 跳转到编辑角色页面
     */
    editRole(roleId) {
        dialog.layer.open({
            type: 2,
            title: false,
            area: ['100%', '100%'],
            content: `${this.config.apiUrls.edit}?id=${roleId}`
        });
    }

    /**
     * 跳转到分配权限页面
     */
    assignPermissions(roleId) {
        dialog.layer.open({
            type: 2,
            title: false,
            area: ['100%', '100%'],
            content: `${this.config.apiUrls.assignMenu}?roleId=${roleId}`
        });
    }

    /**
     * 删除角色
     */
    async deleteRole(roleId) {
        try {
            const confirmed = await dialog.confirm('确认要删除该角色吗？');
            if (!confirmed) {
                return;
            }

            fetch(`${this.config.apiUrls.delete}?id=${roleId}`, {
                method: 'DELETE'
            })
                .then(response => response.json())
                .then(data => {
                    if (data.code === 0) {
                        this.loadRoleList();
                    } else if(data.code===401){
                        if (window.parent !== window) {
                            // 通知父页面跳转到登录页
                            window.parent.postMessage({
                                type: 'AUTH_EXPIRED',
                                message: '登录已过期，请重新登录'
                            }, '*');
                        }
                    }else {
                        dialog.error('删除失败：' + (data.message || '未知错误'));
                    }
                })
                .catch(error => {
                    dialog.error('删除失败：' + error.message);
                });
        } catch (error) {
            if (error !== 'dialog_closed') {
                dialog.error('操作取消');
            }
        }
    }

    /**
     * 格式化日期
     */
    formatDate(dateStr) {
        if (!dateStr) return '-';
        const date = new Date(dateStr);
        return date.toLocaleString('zh-CN', {
            year: 'numeric',
            month: '2-digit',
            day: '2-digit',
            hour: '2-digit',
            minute: '2-digit',
            second: '2-digit',
            hour12: false
        });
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
    // 创建角色管理实例并暴露给全局
    window.role = new Role();
}); 