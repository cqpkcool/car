document.addEventListener('DOMContentLoaded', function() {
    const form = document.getElementById('addTenantForm');
    const submitBtn = document.querySelector('.btn-submit');

    form.addEventListener('submit', async function(e) {
        e.preventDefault();

        // 获取表单数据
        const formData = {
            TenantName: document.getElementById('tenantName').value.trim(),
            Status: parseInt(document.getElementById('status').value)
        };

        // 表单验证
        if (!formData.TenantName) {
            dialog.error('请输入租户名称');
            return;
        }

        // 禁用提交按钮
        submitBtn.disabled = true;
        submitBtn.innerHTML = '保存中...';

        try {
            const response = await fetch('/api/system/systenant/create', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json'
                },
                body: JSON.stringify(formData)
            });

            const result = await response.json();

            if (result.code === 0) {
                window.location.href = '/api/system/systenant/tenant';
            } else {
                dialog.error(result.message || '添加失败');
                // 启用提交按钮
                submitBtn.disabled = false;
                submitBtn.innerHTML = '保存';
            }
        } catch (error) {
            console.error('Error:', error);
            dialog.error('系统错误，请稍后重试');
            // 启用提交按钮
            submitBtn.disabled = false;
            submitBtn.innerHTML = '保存';
        }
    });
});

// 显示消息提示
function showMessage(message, type = 'info') {
    const messageDiv = document.createElement('div');
    messageDiv.className = `message message-${type}`;
    messageDiv.textContent = message;
    document.body.appendChild(messageDiv);

    // 3秒后自动移除消息
    setTimeout(() => {
        messageDiv.remove();
    }, 3000);
} 