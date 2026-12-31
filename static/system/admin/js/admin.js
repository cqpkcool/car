// 常量定义
const API = {
    MENU_TREE: '/api/system/sysmenu/tree',
    LOGOUT: '/logout',
    CHANGE_PASSWORD: '/api/system/sysuser/change-password'
};

const DOM_IDS = {
    MENU_CONTAINER: 'menu-container',
    CONTENT_AREA: 'content-area',
    START_MENU: 'startMenu',
    CHANGE_PASSWORD_MODAL: 'changePasswordModal',
    CHANGE_PASSWORD_FORM: 'changePasswordForm'
};

// 工具函数
const utils = {
    async fetchWithAuth(url, options = {}) {
        const token = localStorage.getItem('token');
        const defaultOptions = {
            headers: {
                'Authorization': `Bearer ${token}`,
                'Content-Type': 'application/json'
            }
        };
        
        try {
            const response = await fetch(url, { ...defaultOptions, ...options });
            
            // 检查认证状态
            if (response.status === 401) {
                // 清除本地token
                localStorage.removeItem('token');
                // 跳转到登录页面
                window.location.href = '/login';
                return;
            }
            
            if (!response.ok) throw new Error(`请求失败: ${response.statusText}`);
            return await response.json();
        } catch (error) {
            console.error('请求出错:', error);
            throw error;
        }
    },
    
    toggleElements(elements, className) {
        elements.forEach(el => el?.classList.remove(className));
    },
    
    showModal(modalElement) {
        if (modalElement) modalElement.style.display = 'block';
    },
    
    hideModal(modalElement) {
        if (modalElement) modalElement.style.display = 'none';
    }
};

// 菜单管理类
class MenuManager {
    static async loadMenu() {
        try {
            const menuData = await utils.fetchWithAuth(API.MENU_TREE);
            if (menuData.code === 0 && menuData.data) {
                this.renderMenu(menuData.data, document.getElementById(DOM_IDS.MENU_CONTAINER));
            }
        } catch (error) {
            console.error('加载菜单失败:', error);
        }
    }
    
    static renderMenu(menuItems, container) {
        const menuItemsContainer = container.querySelector('.menu-items') || container;
        
        menuItems.forEach(item => {
            if (item.type !== 3) {
                const menuItem = this.createMenuItem(item);
                
                if (item.type === 1 && item.children?.length > 0) {
                    this.handleDirectoryItem(item, menuItem, menuItemsContainer);
                } else {
                    this.handleMenuPageItem(item, menuItem, menuItemsContainer);
                }
            }
        });
    }
    
    static createMenuItem(item) {
        const menuItem = document.createElement('div');
        menuItem.className = 'menu-item';
        menuItem.setAttribute('data-type', item.type);
        menuItem.textContent = item.name;
        return menuItem;
    }
    
    static handleDirectoryItem(item, menuItem, container) {
        const submenu = document.createElement('div');
        submenu.className = 'submenu';
        
        const menuChildren = item.children.filter(child => child.type !== 3);
        this.renderMenu(menuChildren, submenu);
        
        menuItem.addEventListener('click', (e) => {
            e.stopPropagation();
            
            const siblingMenuItems = menuItem.parentElement.querySelectorAll('.menu-item');
            const siblingSubmenus = menuItem.parentElement.querySelectorAll('.submenu');
            
            utils.toggleElements(siblingMenuItems, 'active');
            utils.toggleElements(siblingSubmenus, 'active');
            
            menuItem.classList.toggle('active');
            submenu.classList.toggle('active');
        });
        
        container.appendChild(menuItem);
        container.appendChild(submenu);
    }
    
    static handleMenuPageItem(item, menuItem, container) {
        if (item.path && item.path) {
            menuItem.addEventListener('click', () => {
                // 更新页面标题
                const pageTitle = document.querySelector('.page-title');
                if (pageTitle) {
                    pageTitle.textContent = item.name;
                }
                window.pageManager.openPage(item.path, item.path);
                
                utils.toggleElements(document.querySelectorAll('.menu-item'), 'active');
                utils.toggleElements(document.querySelectorAll('.submenu'), 'active');
                
                menuItem.classList.add('active');
                const parentSubmenu = menuItem.closest('.submenu');
                if (parentSubmenu) {
                    parentSubmenu.classList.add('active');
                    const parentMenuItem = parentSubmenu.previousElementSibling;
                    if (parentMenuItem) parentMenuItem.classList.add('active');
                }
            });
        }
        container.appendChild(menuItem);
    }
}

// 开始菜单管理类
class StartMenuManager {
    static init() {
        const startButton = document.querySelector('.start-button');
        const startMenu = document.getElementById(DOM_IDS.START_MENU);
        
        startButton.addEventListener('click', (e) => {
            e.stopPropagation();
            startMenu.classList.toggle('active');
            startButton.classList.toggle('active');
        });
        
        document.addEventListener('click', (e) => {
            if (!startMenu.contains(e.target) && !startButton.contains(e.target)) {
                startMenu.classList.remove('active');
                startButton.classList.remove('active');
            }
        });
        
        this.loadStartMenuContent();
    }
    
    static async loadStartMenuContent() {
        try {
            const menuData = await utils.fetchWithAuth(API.MENU_TREE);
            if (menuData.code === 0 && menuData.data) {
                this.renderStartMenu(menuData.data, document.getElementById(DOM_IDS.START_MENU));
            }
        } catch (error) {
            console.error('加载开始菜单失败:', error);
        }
    }
    
    static renderStartMenu(menuItems, container) {
        const menuItemsContainer = container.querySelector('.menu-items') || container;
        
        menuItems.forEach(item => {
            if (item.type === 1) {
                const menuItem = document.createElement('div');
                menuItem.className = 'menu-item';
                menuItem.setAttribute('data-type', item.type);
                menuItem.textContent = item.name;
                menuItem.dataset.menuData = JSON.stringify(item);
                
                menuItem.addEventListener('click', (e) => {
                    e.stopPropagation();
                    document.getElementById(DOM_IDS.START_MENU).classList.remove('active');
                    document.querySelector('.start-button').classList.remove('active');
                    this.expandSidebarMenu(item);
                });
                
                menuItemsContainer.appendChild(menuItem);
            }
        });
    }
    
    static expandSidebarMenu(menuData) {
        const sidebarContainer = document.getElementById(DOM_IDS.MENU_CONTAINER);
        const menuItemsContainer = sidebarContainer.querySelector('.menu-items');
        menuItemsContainer.innerHTML = '';
        
        MenuManager.renderMenu([menuData], sidebarContainer);
        
        const firstMenuItem = menuItemsContainer.querySelector('.menu-item');
        const firstSubmenu = menuItemsContainer.querySelector('.submenu');
        if (firstMenuItem && firstSubmenu) {
            firstMenuItem.classList.add('active');
            firstSubmenu.classList.add('active');
        }
    }
}

// 密码管理类
class PasswordManager {
    static init() {
        const modal = document.getElementById(DOM_IDS.CHANGE_PASSWORD_MODAL);
        const form = document.getElementById(DOM_IDS.CHANGE_PASSWORD_FORM);
        
        document.getElementById('changePasswordBtn').addEventListener('click', () => utils.showModal(modal));
        document.getElementById('cancelChangePassword').addEventListener('click', () => {
            utils.hideModal(modal);
            form.reset();
        });
        
        window.addEventListener('click', (event) => {
            if (event.target === modal) {
                utils.hideModal(modal);
                form.reset();
            }
        });
        
        this.handleFormSubmit(form, modal);
    }
    
    static async handleFormSubmit(form, modal) {
        form.addEventListener('submit', async (e) => {
            e.preventDefault();
            
            const oldPassword = document.getElementById('oldPassword').value;
            const newPassword = document.getElementById('newPassword').value;
            const confirmPassword = document.getElementById('confirmPassword').value;
            
            if (newPassword !== confirmPassword) {
                alert('新密码和确认密码不一致！');
                return;
            }
            
            try {
                const response = await utils.fetchWithAuth(API.CHANGE_PASSWORD, {
                    method: 'POST',
                    body: JSON.stringify({ oldPassword, newPassword })
                });
                
                if (response && response.code === 0) {
                    alert('密码修改成功！');
                    utils.hideModal(modal);
                    form.reset();
                } else {
                    alert((response && response.message) || '密码修改失败！');
                }
            } catch (error) {
                console.error('修改密码出错：', error);
                alert('修改密码失败，请稍后重试！');
            }
        });
    }
}

// 初始化
document.addEventListener('DOMContentLoaded', () => {
    const token = localStorage.getItem('token');
    if (!token) {
        window.location.href = '/login';
        return;
    }
    
    // 监听来自iframe的认证过期消息
    window.addEventListener('message', (event) => {
        // 验证消息来源的安全性
        if (event.origin !== window.location.origin) {
            return;
        }
        
        if (event.data && event.data.type === 'AUTH_EXPIRED') {
            // 清除本地存储的token
            localStorage.removeItem('token');
            // 显示提示消息
            if (event.data.message) {
                alert(event.data.message);
            }
            // 跳转到登录页面
            window.location.href = '/login';
        }
    });
    
    // 加载菜单
    MenuManager.loadMenu();
    
    // 初始化开始菜单
    StartMenuManager.init();
    
    // 初始化密码管理
    PasswordManager.init();
    
    // 绑定退出登录
    document.getElementById('logoutBtn')?.addEventListener('click', async () => {
        try {
            const response = await utils.fetchWithAuth(API.LOGOUT, { method: 'POST' });
            if (response.code === 0) {
                localStorage.removeItem('token');
                if (response.data && response.data.redirectUrl) {
                    window.location.href = response.data.redirectUrl;
                } else {
                    window.location.href = '/login';
                }
            }
        } catch (error) {
            console.error('退出登录失败:', error);
        }
    });
    
    // 绑定其他按钮事件
    document.getElementById('closeButton')?.addEventListener('click', () => pageManager.closePage());
    document.getElementById('openNewWindowBtn')?.addEventListener('click', () => {
        const contentFrame = document.getElementById(DOM_IDS.CONTENT_AREA);
        if (contentFrame.src) window.open(contentFrame.src, '_blank');
    });
}); 