// 页面加载完成后执行
document.addEventListener('DOMContentLoaded', function() {
    // 从URL获取角色ID
    const urlParams = new URLSearchParams(window.location.search);
    const roleId = urlParams.get('id');
    
    if (!roleId) {
        dialog.error({
            content: '未找到角色ID'
        });
        onBackClick();
        return;
    }

    // 初始化下拉框
    initDropdowns();
    
    // 加载角色信息
    loadRoleInfo(roleId);
});

// 初始化下拉框
function initDropdowns() {
    // 状态下拉框
    const statusOptions = [
        { value: '1', text: '启用' },
        { value: '0', text: '禁用' }
    ];
    
    const statusDropdown = document.getElementById('statusDropdown');
    statusDropdown.innerHTML = '';
    
    statusOptions.forEach(option => {
        const item = document.createElement('div');
        item.className = 'dropdown-item';
        item.textContent = option.text;
        item.setAttribute('data-value', option.value);
        
        item.addEventListener('click', () => {
            document.getElementById('statusInput').value = option.text;
            document.getElementById('status').value = option.value;
            statusDropdown.style.display = 'none';
        });
        
        statusDropdown.appendChild(item);
    });
    
    // 绑定下拉框点击事件
    bindDropdownEvents();
}

// 绑定下拉框事件
function bindDropdownEvents() {
    const dropdowns = document.querySelectorAll('.custom-select-container');
    
    dropdowns.forEach(dropdown => {
        const input = dropdown.querySelector('.custom-select-input');
        const dropdownList = dropdown.querySelector('.custom-select-dropdown');
        
        if (input && dropdownList) {
            // 点击输入框显示下拉列表
            input.addEventListener('click', (e) => {
                e.stopPropagation();
                
                // 关闭其他下拉框
                document.querySelectorAll('.custom-select-dropdown').forEach(el => {
                    if (el !== dropdownList) {
                        el.style.display = 'none';
                    }
                });
                
                dropdownList.style.display = dropdownList.style.display === 'block' ? 'none' : 'block';
                
                // 定位下拉框
                const rect = input.getBoundingClientRect();
                dropdownList.style.width = rect.width + 'px';
                dropdownList.style.top = (rect.bottom + window.scrollY) + 'px';
                dropdownList.style.left = (rect.left + window.scrollX) + 'px';
            });
        }
    });
    
    // 点击页面其他地方关闭所有下拉框
    document.addEventListener('click', () => {
        document.querySelectorAll('.custom-select-dropdown').forEach(el => {
            el.style.display = 'none';
        });
    });
}



// 加载角色信息
async function loadRoleInfo(roleId) {
    try {
        const response = await fetch(`/api/system/sysroles/info?id=${roleId}`);
        const result = await response.json();
        
        if (result.code === 0 && result.data) {
            const role = result.data;
            document.getElementById('roleId').value = role.id;
            document.getElementById('roleName').value = role.role_name;
            document.getElementById('roleCode').value = role.role_code;
            document.getElementById('status').value = role.status;
            
            // 设置状态显示值
            document.getElementById('statusInput').value = role.status === 1 ? '启用' : '禁用';
        } else {
            dialog.error({
                content: '获取角色信息失败：' + (result.msg || '未知错误')
            });
        }
    } catch (error) {
        console.error('Error:', error);
        dialog.error({
            content: '获取角色信息失败：' + error.message
        });
    }
}

// 表单提交处理
async function submitForm(event) {
    event.preventDefault();
    
    const roleId = document.getElementById('roleId').value;
    const submitBtn = document.querySelector('.btn.btn-primary');
    
    // 获取表单数据
    const formData = {
        id: parseInt(roleId),
        role_name: document.getElementById('roleName').value.trim(),
        role_code: document.getElementById('roleCode').value.trim(),
        status: parseInt(document.getElementById('status').value)
    };

    // 表单验证
    if (!validateForm(formData)) {
        return false;
    }

    // 禁用提交按钮
    submitBtn.disabled = true;
    submitBtn.innerHTML = '⏳ 保存中...';

    try {
        const response = await fetch('/api/system/sysroles/update', {
            method: 'PUT',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify(formData)
        });

        const result = await response.json();
        
        if (result.code === 0) {
            // 成功后关闭弹窗并刷新父页面的列表
            onBackClick();
        } else {
            dialog.error({
                content: '更新角色失败：' + result.msg
            });
            // 恢复提交按钮
            submitBtn.disabled = false;
            submitBtn.innerHTML = '💾 保存';
        }
    } catch (error) {
        console.error('Error:', error);
        dialog.error({
            content: '更新角色失败：' + error.message
        });
        // 恢复提交按钮
        submitBtn.disabled = false;
        submitBtn.innerHTML = '💾 保存';
    }

    return false;
}

// 关闭当前页面
function onBackClick() {
    if (window.parent && window.parent.role && typeof window.parent.role.loadRoleList === 'function') {
        // 刷新父窗口的角色列表
        window.parent.role.loadRoleList();
    }
    
    // 关闭弹窗
    if (window.parent && window.parent.dialog && window.parent.dialog.layer) {
        window.parent.dialog.layer.closeAll();
    } else {
        window.close();
    }
}

// 表单验证
function validateForm(formData) {
    if (!formData.role_name) {
        dialog.error({
            content: '请输入角色名称'
        });
        return false;
    }
    
    if (!formData.role_code) {
        dialog.error({
            content: '请输入角色编码'
        });
        return false;
    }
    
    return true;
} 