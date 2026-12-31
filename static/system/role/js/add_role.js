// 更新节点样式
function updateNodeStyle(node, checked) {
    if (checked) {
        node.classList.add('selected');
    } else {
        node.classList.remove('selected');
    }
}

// 更新父节点复选框状态
function updateParentCheckbox(node) {
    const parentNode = node.parentElement.closest('.tree-node');
    if (!parentNode) return;

    const parentCheckbox = parentNode.querySelector('.tree-checkbox');
    const siblingCheckboxes = parentNode.querySelectorAll(':scope > .tree-children .tree-node > .tree-content > .tree-label > .tree-checkbox');
    
    const allChecked = Array.from(siblingCheckboxes).every(cb => cb.checked);
    const someChecked = Array.from(siblingCheckboxes).some(cb => cb.checked);
    
    parentCheckbox.checked = allChecked;
    parentCheckbox.indeterminate = !allChecked && someChecked;
    
    // 更新父节点样式
    updateNodeStyle(parentNode, allChecked);

    // 递归更新上层节点
    updateParentCheckbox(parentNode);
}


// 页面加载完成后执行
document.addEventListener('DOMContentLoaded', function() {
    initDropdowns();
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
    
    // 设置默认值
    document.getElementById('statusInput').value = '启用';
    document.getElementById('status').value = '1';
    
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

// 表单提交处理
async function submitForm(event) {
    event.preventDefault();
    
    // 获取表单数据
    const data = {
        role_name: document.getElementById('roleName').value.trim(),
        role_code: document.getElementById('roleCode').value.trim(),
        status: parseInt(document.getElementById('status').value)
    };
    
    if (!data.role_name) {
        dialog.error({
            content: '请输入角色名称'
        });
        return;
    }
    
    if (!data.role_code) {
        dialog.error({
            content: '请输入角色编码'
        });
        return;
    }
    
    try {
        const response = await fetch('/api/system/sysroles/create', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify(data)
        });
        
        const result = await response.json();
        
        if (!response.ok) {
            throw new Error(result.message || '创建角色失败');
        }
        
        // 成功后关闭弹窗并刷新父页面的列表
        onBackClick();
    } catch (error) {
        console.error('Error creating role:', error);
        dialog.error({
            content: error.message || '创建角色失败，请重试'
        });
    }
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

// 显示错误信息
function showError(message) {
    const errorDiv = document.createElement('div');
    errorDiv.className = 'error-message';
    errorDiv.innerHTML = `⚠️${message}`;
    
    const form = document.getElementById('roleForm');
    form.insertBefore(errorDiv, form.firstChild);
    
    setTimeout(() => {
        errorDiv.remove();
    }, 5000);
}

// 显示成功信息
function showSuccess(message) {
    alert(message);
} 