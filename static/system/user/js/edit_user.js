// 页面加载完成后执行
document.addEventListener('DOMContentLoaded', async function() {
    // 从 URL 获取用户 ID
    const urlParams = new URLSearchParams(window.location.search);
    const userId = urlParams.get('id');
    
    if (!userId) {
        dialog.error('未找到用户ID');
        onBackClick();
        return;
    }

    // 先加载角色列表，再加载用户信息
    await loadRoles();  // 等待角色列表加载完成
    await loadUserInfo(userId);  // 然后加载用户信息
});

// 加载用户信息
async function loadUserInfo(userId) {
    try {
        const response = await fetch(`/api/system/sysuser/info/${userId}`);
        const data = await response.json();
        
        if (data.code === 0 && data.data) {
            const user = data.data;
            document.getElementById('userId').value = user.id;
            document.getElementById('username').value = user.username;
            document.getElementById('realName').value = user.real_name || '';
            document.getElementById('email').value = user.email || '';
            document.getElementById('mobile').value = user.mobile || '';
            document.getElementById('status').value = user.status;
            // 设置磁盘配额，从字节转换为GB
            document.getElementById('diskQuota').value = (user.disk_quota / (1024 * 1024 * 1024)).toFixed(1);
            // 如果有角色信息，选中对应的角色
            if (user.role_ids && user.role_ids.length > 0) {
                user.role_ids.forEach(roleId => {
                    const checkbox = document.querySelector(`input[name="roles"][value="${roleId}"]`);
                    if (checkbox) {
                        checkbox.checked = true;
                    }
                });
            }
        } else {
            showError('获取用户信息失败：' + (data.message || '未知错误'));
        }
    } catch (error) {
        showError('获取用户信息失败：' + error.message);
    }
}

// 加载角色列表
async function loadRoles() {
    try {
        const response = await fetch('/api/system/sysroles/list');
        const data = await response.json();
        
        if (data.code === 0 && data.data && data.data.list) {
            const roleCheckboxes = document.getElementById('roleCheckboxes');
            data.data.list.forEach(role => {
                const label = document.createElement('label');
                const checkbox = document.createElement('input');
                checkbox.type = 'checkbox';
                checkbox.name = 'roles';
                checkbox.value = role.id;
                label.appendChild(checkbox);
                label.appendChild(document.createTextNode(role.role_name));
                roleCheckboxes.appendChild(label);
            });
        } else {
            showError('加载角色列表失败：' + (data.message || '返回数据格式错误'));
        }
    } catch (error) {
        showError('加载角色列表失败：' + error.message);
    }
}

// 表单提交处理
async function submitForm(event) {
    event.preventDefault();
    
    // 获取表单数据
    const formData = {
        id: parseInt(document.getElementById('userId').value),
        real_name: document.getElementById('realName').value,
        email: document.getElementById('email').value,
        mobile: document.getElementById('mobile').value,
        status: parseInt(document.getElementById('status').value),
        disk_quota: parseFloat(document.getElementById('diskQuota').value || 1.0) * 1024 * 1024 * 1024 // 转换为字节
    };

    // 获取选中的角色
    const roleCheckboxes = document.querySelectorAll('input[name="roles"]:checked');
    formData.role_ids = Array.from(roleCheckboxes).map(cb => parseInt(cb.value));

    // 表单验证
    if (!validateForm(formData)) {
        return false;
    }

    try {
        const response = await fetch('/api/system/sysuser/update', {
            method: 'PUT',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify(formData)
        });

        const data = await response.json();
        
        if (data.code === 0) {
            await dialog.success('更新成功');
            
            // 刷新父窗口的用户列表
            if (window.parent && window.parent.user && typeof window.parent.user.loadUserList === 'function') {
                window.parent.user.loadUserList();
            }
            
            // 关闭弹窗
            onBackClick();
        }else if(data.code===401){
            if (window.parent !== window) {
                // 通知父页面跳转到登录页
                window.parent.postMessage({
                    type: 'AUTH_EXPIRED',
                    message: '登录已过期，请重新登录'
                }, '*');
            }
        } else {
            showError('更新用户失败：' + data.message);
        }
    } catch (error) {
        showError('更新用户失败：' + error.message);
    }

    return false;
}

// 关闭当前页面
function onBackClick() {
    if (window.parent && window.parent.user && typeof window.parent.user.loadUserList === 'function') {
        // 刷新父窗口的用户列表
        window.parent.user.loadUserList();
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
    // 邮箱验证
    if (formData.email && !validateEmail(formData.email)) {
        showError('邮箱格式不正确');
        return false;
    }

    // 手机号验证
    if (formData.mobile && !validateMobile(formData.mobile)) {
        showError('手机号格式不正确');
        return false;
    }

    return true;
}

// 邮箱格式验证
function validateEmail(email) {
    const re = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
    return re.test(email);
}

// 手机号格式验证
function validateMobile(mobile) {
    const re = /^1[3-9]\d{9}$/;
    return re.test(mobile);
}

// 显示错误信息
function showError(message) {
    dialog.error(message);
} 