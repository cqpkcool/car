// 租户管理模块
class Tenant {
    constructor() {
        // 初始化配置
        this.currentPage = 1;
        this.pageSize = 10;
        this.total = 0;
        this.totalPages = 0;
        this.selectedIds = [];
        
        // API URL配置
        this.config = {
            apiUrls: {
                list: '/api/system/systenant/list',
                add: '/view/system/systenant/add',
                edit: '/view/system/systenant/edit',
                detail: '/view/system/systenant/detail',
                delete: '/api/system/systenant/delete',
                enable: '/api/system/systenant/enable',
                disable: '/api/system/systenant/disable'
            }
        };
        
        // 初始化加载
        document.addEventListener('DOMContentLoaded', () => {
            this.init();
        });
    }
    
    // 初始化
    init() {
        this.loadTenants();
    }
    
    // 加载租户列表
    loadTenants() {
        // 显示加载动画
        const loadingSpinner = document.querySelector('.loading-spinner');
        if (loadingSpinner) {
            loadingSpinner.style.display = 'block';
        }
        
        // 获取查询参数
        let tenantName = '';
        let status = '';
        
        const tenantNameElement = document.getElementById('tenantName');
        if (tenantNameElement) {
            tenantName = tenantNameElement.value.trim();
        }
        
        const statusElement = document.getElementById('status');
        if (statusElement) {
            status = statusElement.value;
        }
        
        // 构建请求参数
        const params = new URLSearchParams({
            page: this.currentPage,
            size: this.pageSize,
            tenantName: tenantName
        });
        
        if (status !== '') {
            params.append('status', status);
        }
        
        // 发送请求
        fetch(`${this.config.apiUrls.list}?${params.toString()}`)
            .then(response => response.json())
            .then(result => {
                if (result.code === 0) {
                    this.renderTable(result.data.list);
                    this.updatePagination(result.data.total);
                } else {
                    if (window.dialog) {
                        dialog.error(result.msg || '加载失败');
                    } else {
                        console.error(result.msg || '加载失败');
                    }
                }
            })
            .catch(error => {
                console.error('Error:', error);
                if (window.dialog) {
                    dialog.error('系统错误，请稍后重试');
                }
            })
            .finally(() => {
                // 隐藏加载动画
                if (loadingSpinner) {
                    loadingSpinner.style.display = 'none';
                }
            });
    }
    
    // 渲染表格
    renderTable(data) {
        const tbody = document.getElementById('tenantTableBody');
        if (!tbody) return;
        
        tbody.innerHTML = '';
        
        if (!data || data.length === 0) {
            const tr = document.createElement('tr');
            tr.innerHTML = '<td colspan="6" class="text-center">暂无数据</td>';
            tbody.appendChild(tr);
            return;
        }
        
        data.forEach(item => {
            // 将行数据转换为JSON字符串并进行URI编码
            const jsonData = encodeURIComponent(JSON.stringify(item));
            
            const tr = document.createElement('tr');
            tr.innerHTML = `
                <td>
                    <input type="checkbox" class="row-checkbox" value="${item.id}" data-json="${jsonData}" onclick="tenant.toggleSelect(this)">
                </td>
                <td>${item.id || '-'}</td>
                <td>${item.tenant_name || '-'}</td>
                <td>
                    <span class="status-badge ${item.status === 1 ? 'status-enabled' : 'status-disabled'}">
                        ${item.status === 1 ? '启用' : '禁用'}
                    </span>
                </td>
                <td>${this.formatDateTime(item.create_time) || '-'}</td>
                <td>
                    <div class="action-buttons">
                        <button class="action-btn action-btn-view" onclick="tenant.viewTenant(${item.id})">查看</button>
                        <button class="action-btn action-btn-edit" onclick="tenant.editTenant(${item.id})">编辑</button>
                        <button class="action-btn action-btn-delete" onclick="tenant.deleteTenant(${item.id})">删除</button>
                        ${item.status === 1 
                            ? `<button class="action-btn action-btn-disable" onclick="tenant.disableTenant(${item.id})">禁用</button>` 
                            : `<button class="action-btn action-btn-enable" onclick="tenant.enableTenant(${item.id})">启用</button>`
                        }
                    </div>
                </td>
            `;
            tbody.appendChild(tr);
        });
    }
    
    // 更新分页
    updatePagination(total) {
        this.total = total;
        this.totalPages = Math.ceil(total / this.pageSize);
        
        // 更新分页信息
        const totalRecordsElement = document.getElementById('totalRecords');
        const totalPagesElement = document.getElementById('totalPages');
        const pageSizeElement = document.getElementById('pageSize');
        const pageInputElement = document.getElementById('pageInput');
        
        if (totalRecordsElement) {
            totalRecordsElement.textContent = total;
        }
        
        if (totalPagesElement) {
            totalPagesElement.textContent = this.totalPages;
        }
        
        if (pageSizeElement) {
            pageSizeElement.value = this.pageSize;
        }
        
        if (pageInputElement) {
            pageInputElement.value = this.currentPage;
            pageInputElement.max = this.totalPages;
        }
        
        // 更新分页按钮
        const pagination = document.getElementById('pagination');
        if (!pagination) return;
        
        const pageButtons = pagination.querySelectorAll('.page-btn:not(:first-child):not(:last-child):not(.pagination-goto button)');
        
        // 移除现有的页码按钮
        pageButtons.forEach(button => button.remove());
        
        // 添加新的页码按钮
        const prevBtn = pagination.querySelector('.page-btn:first-child');
        const nextBtn = pagination.querySelector('.page-btn:last-child');
        
        if (prevBtn && nextBtn) {
            // 禁用或启用上一页/下一页按钮
            prevBtn.disabled = this.currentPage === 1;
            nextBtn.disabled = this.currentPage === this.totalPages;
            
            // 在上一页和下一页按钮之间添加页码按钮
            const pageBtn = document.createElement('button');
            pageBtn.className = 'page-btn active';
            pageBtn.textContent = this.currentPage;
            prevBtn.insertAdjacentElement('afterend', pageBtn);
        }
    }
    
    // 搜索
    doSearch() {
        this.currentPage = 1;
        this.loadTenants();
    }
    
    // 重置搜索
    resetSearch() {
        const tenantNameElement = document.getElementById('tenantName');
        const statusElement = document.getElementById('status');
        
        if (tenantNameElement) {
            tenantNameElement.value = '';
        }
        
        if (statusElement) {
            statusElement.value = '';
        }
        
        this.currentPage = 1;
        this.loadTenants();
    }
    
    // 切换页码
    goToPage(direction) {
        if (direction === 'prev' && this.currentPage > 1) {
            this.currentPage--;
        } else if (direction === 'next' && this.currentPage < this.totalPages) {
            this.currentPage++;
        }
        this.loadTenants();
    }
    
    // 跳转到指定页
    goToSpecificPage() {
        const pageInput = document.getElementById('pageInput');
        if (!pageInput) return;
        
        let page = parseInt(pageInput.value);
        
        if (isNaN(page) || page < 1) {
            page = 1;
        } else if (page > this.totalPages) {
            page = this.totalPages;
        }
        
        this.currentPage = page;
        pageInput.value = page;
        this.loadTenants();
    }
    
    // 改变每页显示数量
    changePageSize() {
        const pageSizeElement = document.getElementById('pageSize');
        if (!pageSizeElement) return;
        
        this.pageSize = parseInt(pageSizeElement.value);
        this.currentPage = 1;
        this.loadTenants();
    }
    
    // 添加租户
    addTenant() {
        // 检查是否有选中的记录
        const selectedCheckboxes = document.querySelectorAll('.row-checkbox:checked');
        if (selectedCheckboxes.length > 0) {
            // 获取第一个选中记录的数据
            const id = selectedCheckboxes[0].value;
            
            // 带上主键数据打开新增页面
            dialog.layer.open({
                type: 2,
                title: false,
                area: ['100%', '100%'],
                content: `${this.config.apiUrls.add}?id=${id}`
            });
        } else {
            // 没有选中记录，正常打开新增页面
            dialog.layer.open({
                type: 2,
                title: false,
                area: ['100%', '100%'],
                content: this.config.apiUrls.add
            });
        }
    }
    
    // 查看租户详情
    viewTenant(id) {
        dialog.layer.open({
            type: 2,
            title: false,
            area: ['100%', '100%'],
            content: `${this.config.apiUrls.detail}?id=${id}`
        });
    }
    
    // 编辑租户
    editTenant(id) {
        dialog.layer.open({
            type: 2,
            title: false,
            area: ['100%', '100%'],
            content: `${this.config.apiUrls.edit}?id=${id}`
        });
    }
    
    // 删除租户
    deleteTenant(id) {
        dialog.confirm('确定要删除该租户吗？').then(confirmed=>{
            if(!confirmed) return;
            fetch('/api/system/systenant/delete', {
                method: 'DELETE',
                headers: {
                    'Content-Type': 'application/json'
                },
                body: JSON.stringify({ id: id })
            })
            .then(response => response.json())
            .then(result => {
                if (result.code === 0) {
                    this.loadTenants();
                } else {
                    dialog.error(result.msg || '删除失败');
                }
            })
            .catch(error => {
                console.error('Error:', error);
                dialog.error('系统错误，请稍后重试');
            });
        });
    }
    
    // 启用租户
    enableTenant(id) {
        fetch('/api/system/systenant/enable', {
            method: 'PUT',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify({ id: id })
        })
        .then(response => response.json())
        .then(result => {
            if (result.code === 0) {
                this.loadTenants();
            } else {
                dialog.error(result.msg || '启用失败');
            }
        })
        .catch(error => {
            console.error('Error:', error);
            dialog.error('系统错误，请稍后重试');
        });
    }
    
    // 禁用租户
    disableTenant(id) {
        fetch('/api/system/systenant/disable', {
            method: 'PUT',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify({ id: id })
        })
        .then(response => response.json())
        .then(result => {
            if (result.code === 0) {
                this.loadTenants();
            } else {
                dialog.error(result.msg || '禁用失败');
            }
        })
        .catch(error => {
            console.error('Error:', error);
            dialog.error('系统错误，请稍后重试');
        });
    }
    
    // 格式化日期时间
    formatDateTime(dateTime) {
        if (!dateTime) return '-';
        const date = new Date(dateTime);
        return date.toLocaleString();
    }
    
    // 全选/取消全选
    toggleSelectAll() {
        const selectAllCheckbox = document.getElementById('selectAll');
        const rowCheckboxes = document.querySelectorAll('.row-checkbox');
        
        rowCheckboxes.forEach(checkbox => {
            checkbox.checked = selectAllCheckbox.checked;
        });
        
        this.updateSelectedIds();
    }
    
    // 切换单个选择
    toggleSelect(checkbox) {
        this.updateSelectedIds();
        
        // 检查是否全部选中
        const selectAllCheckbox = document.getElementById('selectAll');
        const rowCheckboxes = document.querySelectorAll('.row-checkbox');
        const allChecked = Array.from(rowCheckboxes).every(cb => cb.checked);
        
        selectAllCheckbox.checked = allChecked;
    }
    
    // 更新已选ID列表
    updateSelectedIds() {
        const rowCheckboxes = document.querySelectorAll('.row-checkbox:checked');
        this.selectedIds = Array.from(rowCheckboxes).map(cb => cb.value);
    }
}

// 实例化租户管理模块
window.tenant = new Tenant();