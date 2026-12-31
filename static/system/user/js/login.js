// Auth工具对象
const Auth = {
    setToken(token) {
        localStorage.setItem('token', token);
    },
    getToken() {
        // 优先从localStorage获取token
        let token = localStorage.getItem('token');
        // 如果localStorage中没有token，尝试从cookie中获取
        if (!token) {
            token = this.getCookie('token');
        }
        return token;
    },
    removeToken() {
        localStorage.removeItem('token');
        // 同时删除cookie中的token
        this.deleteCookie('token');
    },
    // 获取cookie
    getCookie(name) {
        const value = `; ${document.cookie}`;
        const parts = value.split(`; ${name}=`);
        if (parts.length === 2) return parts.pop().split(';').shift();
        return null;
    },
    // 删除cookie
    deleteCookie(name) {
        document.cookie = name + '=; Path=/; Expires=Thu, 01 Jan 1970 00:00:01 GMT;';
    }
};

let captchaId = '';

// 气泡提示工具对象
const TooltipManager = {
    // 显示气泡提示
    showTooltip(inputId, message) {
        const input = document.getElementById(inputId);
        const tooltip = document.getElementById(inputId + 'Tooltip');
        
        if (input && tooltip) {
            // 添加错误样式
            input.classList.add('error');
            
            // 设置提示内容并显示
            tooltip.textContent = message;
            tooltip.classList.add('show');
            
            // 3秒后自动隐藏
            setTimeout(() => {
                this.hideTooltip(inputId);
            }, 3000);
        }
    },
    
    // 隐藏气泡提示
    hideTooltip(inputId) {
        const input = document.getElementById(inputId);
        const tooltip = document.getElementById(inputId + 'Tooltip');
        
        if (input && tooltip) {
            input.classList.remove('error');
            tooltip.classList.remove('show');
        }
    },
    
    // 隐藏所有气泡提示
    hideAllTooltips() {
        ['username', 'password', 'captcha'].forEach(id => {
            this.hideTooltip(id);
        });
    },
    
    // 根据错误消息显示对应的气泡提示
    showErrorTooltip(message) {
        // 先隐藏所有提示
        this.hideAllTooltips();
        
        // 根据错误消息类型显示对应的气泡提示
        if (message.includes('验证码')) {
            this.showTooltip('captcha', message);
        } else if (message.includes('用户') || message.includes('不存在')) {
            this.showTooltip('username', message);
        } else if (message.includes('密码')) {
            this.showTooltip('password', message);
        } else {
            // 其他错误显示在用户名框
            this.showTooltip('username', message);
        }
    }
};

// 获取验证码
async function refreshCaptcha() {
    const captchaImg = document.getElementById('captchaImage');
    captchaImg.style.opacity = '0.5';
    try {
        const response = await fetch('/captcha');
        const data = await response.json();
        if (data.code === 0) {
            captchaId = data.data.captchaId;
            captchaImg.src = data.data.captchaImg;
        }else if(data.code===401){
            if (window.parent !== window) {
                // 通知父页面跳转到登录页
                window.parent.postMessage({
                    type: 'AUTH_EXPIRED',
                    message: '登录已过期，请重新登录'
                }, '*');
            }
        } else {
            TooltipManager.showErrorTooltip('获取验证码失败');
        }
    } catch (error) {
        TooltipManager.showErrorTooltip('网络错误，请稍后重试');
    } finally {
        captchaImg.style.opacity = '1';
    }
}

// 页面加载完成后的初始化
document.addEventListener('DOMContentLoaded', () => {
    // 点击验证码图片刷新
    document.getElementById('captchaImage').addEventListener('click', refreshCaptcha);
    
    // 页面加载时获取验证码
    refreshCaptcha();

    // 输入框焦点事件 - 隐藏对应的气泡提示
    ['username', 'password', 'captcha'].forEach(id => {
        const input = document.getElementById(id);
        if (input) {
            input.addEventListener('focus', () => {
                TooltipManager.hideTooltip(id);
            });
        }
    });

    // 处理登录表单提交
    document.getElementById('loginForm').addEventListener('submit', async function(e) {
        e.preventDefault();
        
        const submitBtn = this.querySelector('button[type="submit"]');
        submitBtn.disabled = true;
        
        const username = document.getElementById('username').value;
        const password = document.getElementById('password').value;
        const captcha = document.getElementById('captcha').value;
        
        // 隐藏所有提示
        TooltipManager.hideAllTooltips();
        
        try {
            const response = await fetch('/login', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json'
                },
                body: JSON.stringify({
                    username: username,
                    password: password,
                    captcha: captcha,
                    captchaId: captchaId
                })
            });
            
            const data = await response.json();

            if (data.code === 0) {
                // 登录成功，保存token
                Auth.setToken(data.data.token);
                // 跳转到首页
                window.location.href = '/admin';
            } else {
                // 显示错误信息的气泡提示
                TooltipManager.showErrorTooltip(data.message || '登录失败');
                // 刷新验证码
                refreshCaptcha();
            }
        } catch (error) {
            console.error('登录请求失败:', error);
            TooltipManager.showErrorTooltip('网络错误，请稍后重试');
            refreshCaptcha();
        } finally {
            submitBtn.disabled = false;
        }
    });
}); 