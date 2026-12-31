// 用户管理模块

// 用户管理类
class User {
    constructor() {
        // 初始化配置
        this.config = {
            apiUrls: {
                list: '/api/system/sysuser/list',
                delete: '/api/system/sysuser/delete',
                add: '/view/system/sysuser/add',
                edit: '/view/system/sysuser/edit',
                resetPassword: '/api/system/sysuser/reset-password'
            },
            defaultPageSize: 10
        };

        // 分页相关
        this.currentPage = 1;
        this.pageSize = 10;
        this.total = 0;
        this.totalPages = 0;

        // 初始化页面
        document.addEventListener('DOMContentLoaded', () => {
            this.loadUserList();
        });
    }

    // 搜索用户
    searchUsers() {
        const username = document.getElementById('searchUsername')?.value || '';
        const realName = document.getElementById('searchRealName')?.value || '';
        const mobile = document.getElementById('searchMobile')?.value || '';
        const status = document.getElementById('searchStatus')?.value || '';
        
        this.currentPage = 1;
        this.loadUserList();
    }

    // 重置搜索
    resetSearch() {
        const usernameEl = document.getElementById('searchUsername');
        const realNameEl = document.getElementById('searchRealName');
        const mobileEl = document.getElementById('searchMobile');
        const statusEl = document.getElementById('searchStatus');
        
        if (usernameEl) usernameEl.value = '';
        if (realNameEl) realNameEl.value = '';
        if (mobileEl) mobileEl.value = '';
        if (statusEl) statusEl.value = '';
        
        this.currentPage = 1;
        this.loadUserList();
    }

    // 加载用户列表
    loadUserList() {
        const username = document.getElementById('searchUsername')?.value || '';
        const realName = document.getElementById('searchRealName')?.value || '';
        const mobile = document.getElementById('searchMobile')?.value || '';
        const status = document.getElementById('searchStatus')?.value || '';
        
        fetch(`${this.config.apiUrls.list}?page=${this.currentPage}&size=${this.pageSize}&username=${username}&realname=${realName}&mobile=${mobile}&status=${status}`)
            .then(response => response.json())
            .then(data => {
                if (data.code === 0) {
                    this.renderUserList(data.data.list);
                    this.renderPagination(data.data.total);
                }else if(data.code===401){
                    if (window.parent !== window) {
                        // 通知父页面跳转到登录页
                        window.parent.postMessage({
                            type: 'AUTH_EXPIRED',
                            message: '登录已过期，请重新登录'
                        }, '*');
                    }
                } else {
                    dialog.error(data.message || '获取用户列表失败');
                }
            })
            .catch(error => {
                console.error('Error:', error);
                dialog.error('获取用户列表失败');
            });
    }

    // 渲染用户列表
    renderUserList(users) {
        const tbody = document.getElementById('userTableBody');
        tbody.innerHTML = '';
        
        users.forEach(user => {
            const tr = document.createElement('tr');
            tr.innerHTML = `
                <td>${user.username}</td>
                <td>${user.real_name || '-'}</td>
                <td>${user.email || '-'}</td>
                <td>${user.mobile || '-'}</td>
                <td>${user.status === 1 ? '启用' : '禁用'}</td>
                <td>${this.formatDateTime(user.create_time) || '-'}</td>
                <td>
                    <button class="action-btn action-btn-view" onclick="user.editUser(${user.id})" class="btn-primary">编辑</button>
                    <button class="action-btn action-btn-edit" onclick="user.deleteUser(${user.id})" class="btn-danger">删除</button>
                    <button class="action-btn action-btn-delete" onclick="user.resetPassword(${user.id})" class="btn-primary">重置密码</button>
                </td>
            `;
            tbody.appendChild(tr);
        });
    }

    // 编辑用户
    editUser(userId) {
        dialog.layer.open({
            type: 2,
            title: false,
            area: ['100%', '100%'],
            content: `${this.config.apiUrls.edit}?id=${userId}`
        });
    }

    // 新增用户
    addUser() {
        dialog.layer.open({
            type: 2,
            title: false,
            area: ['100%', '100%'],
            content: this.config.apiUrls.add
        });
    }

    // 删除用户
    async deleteUser(id) {
        const confirmed = await dialog.confirm('确认删除该用户吗？');
        if (confirmed) {
            try {
                fetch(`${this.config.apiUrls.delete}/${id}`, {
                    method: 'DELETE'
                })
                    .then(response => response.json())
                    .then(data => {
                        if (data.code === 0) {
                            this.loadUserList();
                        }else if(data.code===401){
                            if (window.parent !== window) {
                                // 通知父页面跳转到登录页
                                window.parent.postMessage({
                                    type: 'AUTH_EXPIRED',
                                    message: '登录已过期，请重新登录'
                                }, '*');
                            }
                        } else {
                            dialog.error(data.message || '删除用户失败');
                        }
                    })
                    .catch(error => {
                        console.error('Error:', error);
                        dialog.error('删除用户失败');
                    });
            } catch (error) {
                console.error('Error:', error);
                dialog.error('删除用户失败');
            }
        }
    }

    // 重置密码
    async resetPassword(id) {
        const confirmed = await dialog.confirm('确认重置该用户的密码吗？');
        if (confirmed) {
            try {
                const response = await fetch(`${this.config.apiUrls.resetPassword}/${id}`, {
                    method: 'POST'
                });
                const data = await response.json();
                
                if (data.code === 0) {
                    await dialog.success(`密码重置成功！新密码为：${data.data}\n请妥善保管并及时修改密码。`);
                }else if(data.code===401){
                    if (window.parent !== window) {
                        // 通知父页面跳转到登录页
                        window.parent.postMessage({
                            type: 'AUTH_EXPIRED',
                            message: '登录已过期，请重新登录'
                        }, '*');
                    }
                } else {
                    dialog.error(data.message || '密码重置失败');
                }
            } catch (error) {
                console.error('Error:', error);
                dialog.error('密码重置失败');
            }
        }
    }

    // 渲染分页
    renderPagination(total) {
        this.total = total;
        this.totalPages = Math.ceil(total / this.pageSize);
        const pagination = document.getElementById('pagination');
        pagination.innerHTML = '';
        
        // 创建分页容器
        const paginationContainer = document.createElement('div');
        paginationContainer.className = 'table-pagination';
        
        // 上一页按钮
        const prevBtn = document.createElement('a');
        prevBtn.className = 'page-btn';
        prevBtn.textContent = '上一页';
        if (this.currentPage === 1) {
            prevBtn.classList.add('disabled');
        }
        prevBtn.onclick = () => {
            if (this.currentPage > 1) {
                this.currentPage--;
                this.loadUserList();
            }
        };
        paginationContainer.appendChild(prevBtn);
        
        // 页码按钮
        for (let i = 1; i <= this.totalPages; i++) {
            const pageBtn = document.createElement('a');
            pageBtn.className = 'page-btn';
            if (i === this.currentPage) {
                pageBtn.classList.add('active');
            }
            pageBtn.textContent = i;
            pageBtn.onclick = () => {
                this.currentPage = i;
                this.loadUserList();
            };
            paginationContainer.appendChild(pageBtn);
        }
        
        // 下一页按钮
        const nextBtn = document.createElement('a');
        nextBtn.className = 'page-btn';
        nextBtn.textContent = '下一页';
        if (this.currentPage === this.totalPages) {
            nextBtn.classList.add('disabled');
        }
        nextBtn.onclick = () => {
            if (this.currentPage < this.totalPages) {
                this.currentPage++;
                this.loadUserList();
            }
        };
        paginationContainer.appendChild(nextBtn);
        
        // 分页信息
        const pageInfo = document.createElement('span');
        pageInfo.className = 'pagination-info';
        pageInfo.textContent = `${this.currentPage}/${this.totalPages}页，共${total}条记录`;
        paginationContainer.appendChild(pageInfo);
        
        // 每页显示数量选择
        const pageSizeSelector = document.createElement('span');
        pageSizeSelector.className = 'pagination-info';
        pageSizeSelector.innerHTML = '每页显示：';
        
        const pageSizeSelect = document.createElement('select');
        [10, 20, 50, 100].forEach(size => {
            const option = document.createElement('option');
            option.value = size;
            option.textContent = size;
            if (size === this.pageSize) {
                option.selected = true;
            }
            pageSizeSelect.appendChild(option);
        });
        
        pageSizeSelect.onchange = () => {
            this.pageSize = parseInt(pageSizeSelect.value);
            this.currentPage = 1;
            this.loadUserList();
        };
        
        pageSizeSelector.appendChild(pageSizeSelect);
        paginationContainer.appendChild(pageSizeSelector);
        
        // 跳转到指定页
        const jumpContainer = document.createElement('div');
        jumpContainer.className = 'pagination-goto';
        
        const jumpLabel = document.createElement('span');
        jumpLabel.textContent = '跳至';
        jumpContainer.appendChild(jumpLabel);
        
        const jumpInput = document.createElement('input');
        jumpInput.type = 'number';
        jumpInput.min = 1;
        jumpInput.max = this.totalPages;
        jumpInput.value = this.currentPage;
        jumpContainer.appendChild(jumpInput);
        
        const jumpText = document.createElement('span');
        jumpText.textContent = '页';
        jumpContainer.appendChild(jumpText);
        
        const jumpBtn = document.createElement('button');
        jumpBtn.textContent = '确定';
        jumpBtn.className = 'page-btn';
        jumpBtn.onclick = () => {
            const page = parseInt(jumpInput.value);
            if (page >= 1 && page <= this.totalPages) {
                this.currentPage = page;
                this.loadUserList();
            } else {
                dialog.error(`请输入有效的页码 (1-${this.totalPages})`);
                jumpInput.value = this.currentPage;
            }
        };
        jumpContainer.appendChild(jumpBtn);
        
        paginationContainer.appendChild(jumpContainer);
        
        pagination.appendChild(paginationContainer);
    }
    
    // 格式化日期时间
    formatDateTime(dateTime) {
        if (!dateTime) return '-';
        const date = new Date(dateTime);
        return date.toLocaleString();
    }
}

// 实例化用户管理模块
window.user = new User(); 