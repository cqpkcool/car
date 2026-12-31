// 页面加载完成后执行
document.addEventListener('DOMContentLoaded', function() {
    // 加载角色列表
    loadRoles();
});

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
        username: (document.getElementById('username').value || '').trim(),
        password: document.getElementById('password').value,
        real_name: (document.getElementById('realName').value || '').trim(),
        email: (document.getElementById('email').value || '').trim(),
        mobile: (document.getElementById('mobile').value || '').trim(),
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

    // 再次检查用户名和密码是否为空
    if (!formData.username) {
        showError('用户名不能为空');
        return false;
    }
    
    if (!formData.password) {
        showError('密码不能为空');
        return false;
    }

    try {
        const response = await fetch('/api/system/sysuser/create', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify(formData)
        });

        const data = await response.json();
        
        if (data.code === 0) {
            await dialog.success('创建成功');
            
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
            await dialog.error(data.message || '创建失败');
        }
    } catch (error) {
        console.error('Error:', error);
        await dialog.error('创建失败：' + error.message);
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
    // 用户名验证
    if (!formData.username || formData.username.trim() === '') {
        showError('用户名不能为空');
        return false;
    }
    
    if (formData.username.length < 3) {
        showError('用户名不能少于3个字符');
        return false;
    }

    // 密码验证
    if (!formData.password || formData.password.trim() === '') {
        showError('密码不能为空');
        return false;
    }
    
    if (formData.password.length < 6) {
        showError('密码不能少于6个字符');
        return false;
    }

    // 确认密码验证
    const confirmPassword = document.getElementById('confirmPassword').value;
    if (formData.password !== confirmPassword) {
        showError('两次输入的密码不一致');
        return false;
    }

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