document.addEventListener('DOMContentLoaded', function() {
    const form = document.getElementById('editTenantForm');
    const submitBtn = document.querySelector('.btn-submit');
    const tenantId = new URLSearchParams(window.location.search).get('id');

    // 如果没有租户ID，返回列表页
    if (!tenantId) {
        showMessage('未找到租户信息', 'error');
        window.location.href = '/api/system/systenant/';
        return;
    }

    // 加载租户信息
    loadTenantInfo(tenantId);

    // 表单提交处理
    form.addEventListener('submit', async function(e) {
        e.preventDefault();

        // 获取表单数据
        const formData = {
            id: parseInt(tenantId),
            TenantName: document.getElementById('tenantName').value.trim(),
            status: parseInt(document.getElementById('status').value)
        };

        // 表单验证
        if (!formData.TenantName) {
            showMessage('请输入租户名称', 'error');
            return;
        }

        // 禁用提交按钮
        submitBtn.disabled = true;
        submitBtn.innerHTML = '保存中...';

        try {
            const response = await fetch('/api/system/systenant/update', {
                method: 'PUT',
                headers: {
                    'Content-Type': 'application/json'
                },
                body: JSON.stringify(formData)
            });

            const result = await response.json();

            if (result.code === 0) {
                showMessage('修改成功', 'success');
                // 返回列表页
                setTimeout(() => {
                    window.location.href = '/api/system/systenant/';
                }, 1000);
            } else {
                showMessage(result.message || '修改失败', 'error');
                // 启用提交按钮
                submitBtn.disabled = false;
                submitBtn.innerHTML = '保存';
            }
        } catch (error) {
            console.error('Error:', error);
            showMessage('系统错误，请稍后重试', 'error');
            // 启用提交按钮
            submitBtn.disabled = false;
            submitBtn.innerHTML = '保存';
        }
    });
});

// 加载租户信息
async function loadTenantInfo(tenantId) {
    const form = document.getElementById('editTenantForm');
    const loadingHtml = '<div class="loading-spinner">加载中...</div>';
    form.innerHTML = loadingHtml;

    try {
        const response = await fetch(`/api/system/systenant/info?id=${tenantId}`);
        const result = await response.json();

        if (result.code === 0 && result.data) {
            // 恢复表单内容
            form.innerHTML = `
                <input type="hidden" id="tenantId" name="tenantId">
                <div class="form-section">
                    <div class="form-group">
                        <label for="tenantName">租户名称：</label>
                        <input type="text" id="tenantName" name="tenantName" required>
                    </div>
                    <div class="form-group">
                        <label for="status">状态：</label>
                        <select id="status" name="status">
                            <option value="1">启用</option>
                            <option value="0">禁用</option>
                        </select>
                    </div>
                </div>
                <div class="form-actions">
                    <button type="submit" class="btn-submit">保存</button>
                    <button type="button" onclick="history.back()" class="btn-cancel">取消</button>
                </div>
            `;

            // 填充表单数据
            document.getElementById('tenantId').value = result.data.id;
            document.getElementById('tenantName').value = result.data.tenantName;
            document.getElementById('status').value = result.data.status;
        } else {
            showMessage('获取租户信息失败', 'error');
            setTimeout(() => {
                window.location.href = '/api/system/systenant/';
            }, 1000);
        }
    } catch (error) {
        console.error('Error:', error);
        showMessage('系统错误，请稍后重试', 'error');
        setTimeout(() => {
            window.location.href = '/api/system/systenant/tenant';
        }, 1000);
    }
}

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