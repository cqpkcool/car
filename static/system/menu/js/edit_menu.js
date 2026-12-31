// 编辑菜单类
class EditMenu {
    constructor() {
        // 初始化配置
        this.config = {
            apiUrls: {
                info: '/api/system/sysmenu/info',
                update: '/api/system/sysmenu/update',
                tree: '/api/system/sysmenu/alltree',
                list: '/api/system/sysmenu/menu'
            }
        };

        // 获取URL中的菜单ID参数
        this.menuId = this.getUrlParam('id');
        
        if (!this.menuId) {
            dialog.error('菜单ID不能为空');
            return;
        }

        // 绑定表单提交事件
        document.getElementById('addMenuForm').addEventListener('submit', this.handleSubmit.bind(this));
        // 绑定菜单类型切换事件
        document.querySelector('select[name="type"]').addEventListener('change', this.handleMenuTypeChange.bind(this));
        
        // 先加载菜单详情
        this.loadMenuInfo().then(menuData => {
            // 再加载菜单树，并在加载完成后设置选中的父菜单
            this.loadMenuTree(menuData);
        });
        
        // 初始化表单字段显示
        this.handleMenuTypeChange();
    }

    /**
     * 获取URL参数
     */
    getUrlParam(name) {
        const urlParams = new URLSearchParams(window.location.search);
        return urlParams.get(name);
    }

    /**
     * 加载菜单详情
     */
    loadMenuInfo() {
        return fetch(`${this.config.apiUrls.info}?id=${this.menuId}`)
            .then(response => response.json())
            .then(data => {
                if (data.code === 0) {
                    // 填充除了父菜单以外的其他表单数据
                    this.fillFormData(data.data);
                    return data.data;
                } else {
                    dialog.error('加载菜单详情失败：' + data.message);
                    return null;
                }
            })
            .catch(error => {
                console.error('Error:', error);
                dialog.error('加载菜单详情失败');
                return null;
            });
    }

    /**
     * 填充表单数据
     */
    fillFormData(menuData) {
        // 设置表单字段值（除了父菜单）
        document.getElementById('name').value = menuData.name;
        document.getElementById('type').value = menuData.type;
        document.getElementById('path').value = menuData.path || '';
        document.getElementById('component').value = menuData.component || '';
        document.getElementById('permission').value = menuData.permission || '';
        document.getElementById('icon').value = menuData.icon || '';
        document.getElementById('sort').value = menuData.sort;
        document.getElementById('status').value = menuData.status;

        // 根据菜单类型显示/隐藏相关字段
        this.handleMenuTypeChange();
    }

    /**
     * 处理菜单类型切换
     */
    handleMenuTypeChange() {
        const menuType = document.querySelector('select[name="type"]').value;
        const formGroups = document.querySelectorAll('.form-group');

        formGroups.forEach(group => {
            const input = group.querySelector('input, select');
            if (!input) return;

            const name = input.getAttribute('name');

            // 所有类型都需要的字段
            const commonFields = ['parent_id', 'name', 'type', 'sort', 'status'];
            if (commonFields.includes(name)) {
                group.style.display = 'block';
                return;
            }

            // 根据类型显示不同字段
            let shouldShow = false;
            switch (menuType) {
                case '1': // 目录
                    shouldShow = ['path', 'icon'].includes(name);
                    break;
                case '2': // 菜单
                    shouldShow = ['path', 'component', 'icon', 'permission'].includes(name);
                    break;
                case '3': // 按钮
                    shouldShow = ['permission'].includes(name);
                    break;
            }

            group.style.display = shouldShow ? 'block' : 'none';

            // 清空隐藏字段的值
            if (group.style.display === 'none') {
                input.value = '';
            }
        });
    }

    /**
     * 加载菜单树
     */
    loadMenuTree(currentMenuData) {
        fetch(this.config.apiUrls.tree)
            .then(response => response.json())
            .then(data => {
                if (data.code === 0) {
                    const select = document.getElementById('parentId');
                    // 清空除了第一个选项外的所有选项
                    while (select.options.length > 1) {
                        select.remove(1);
                    }
                    this.renderMenuOptions(data.data);
                    
                    // 如果有当前菜单数据，设置父菜单的选中状态
                    if (currentMenuData) {
                        select.value = currentMenuData.parent_id;
                    }
                } else {
                    dialog.error('加载菜单树失败：' + data.message);
                }
            })
            .catch(error => {
                console.error('Error:', error);
                dialog.error('加载菜单树失败');
            });
    }

    /**
     * 渲染菜单选项
     */
    renderMenuOptions(menuList, level = 0) {
        const select = document.getElementById('parentId');

        menuList.forEach(menu => {
            // 只显示目录和菜单类型（type=1或2）
            // 排除当前正在编辑的菜单及其子菜单，防止将自己设为自己的父菜单
            if ((menu.type === 1 || menu.type === 2) && menu.id != this.menuId) {
                const option = document.createElement('option');
                option.value = menu.id;

                // 创建树形结构的显示
                let prefix = '';
                for (let i = 0; i < level; i++) {
                    prefix += '　　'; // 两个全角空格表示缩进
                }
                prefix += level > 0 ? '├─ ' : ''; // 添加树形结构符号

                // 添加类型标识
                const typeText = menu.type === 1 ? '[目录] ' : '[菜单] ';
                option.text = prefix + typeText + menu.name;

                select.appendChild(option);

                // 递归渲染子菜单
                if (menu.children && menu.children.length > 0) {
                    this.renderMenuOptions(menu.children, level + 1);
                }
            }
        });
    }

    /**
     * 处理表单提交
     */
    handleSubmit(event) {
        event.preventDefault();

        const formData = new FormData(event.target);
        const menuData = {};

        // 处理表单数据，转换类型
        formData.forEach((value, key) => {
            if (key === 'parent_id' || key === 'type' || key === 'sort' || key === 'status') {
                // 将这些字段转换为数字类型
                menuData[key] = parseInt(value);
            } else {
                // 其他字段保持字符串类型
                menuData[key] = value || ''; // 确保空值为空字符串而不是undefined
            }
        });

        // 添加菜单ID
        menuData.id = parseInt(this.menuId);

        // 根据菜单类型处理必填字段
        const menuType = menuData.type;
        if (menuType === 1) { // 目录
            if (!menuData.path) {
                dialog.error('请输入路由地址');
                return;
            }
            menuData.component = '';
            menuData.permission = '';
        } else if (menuType === 2) { // 菜单
            if (!menuData.path) {
                dialog.error('请输入路由地址');
                return;
            }
            if (!menuData.component) {
                dialog.error('请输入组件路径');
                return;
            }
        } else if (menuType === 3) { // 按钮
            menuData.path = '';
            menuData.component = '';
            menuData.icon = '';
            if (!menuData.permission) {
                dialog.error('请输入权限标识');
                return;
            }
        }

        // 发送更新请求
        fetch(this.config.apiUrls.update, {
            method: 'PUT',
            headers: {
                'Content-Type': 'application/json;charset=UTF-8'
            },
            body: JSON.stringify(menuData)
        })
            .then(response => response.json())
            .then(data => {
                if (data.code === 0) {
                    dialog.success('更新成功');
                    
                    // 关闭弹窗并刷新父窗口的菜单列表
                    const parent = window.parent;
                    
                    // 获取当前编辑的菜单ID，用于展开所有父级菜单
                    const currentMenuId = this.menuId;
                    console.log('编辑菜单成功，当前菜单ID:', currentMenuId);
                    
                    // 先尝试调用onBackClick方法
                    if (typeof parent.onBackClick === 'function') {
                        console.log('调用父窗口的onBackClick方法');
                        // 传递当前菜单ID，用于展开所有父级菜单
                        parent.onBackClick(currentMenuId);
                        return;
                    }
                    
                    // 如果没有onBackClick方法，则尝试刷新菜单列表
                    if (parent && parent.menu) {
                        console.log('刷新父窗口的菜单列表');
                        // 设置需要展开的菜单ID
                        if (currentMenuId) {
                            console.log('设置展开目标菜单ID:', currentMenuId);
                            parent.expandAfterRefresh = currentMenuId;
                        }
                        parent.menu.loadMenuList();
                    }
                    
                    // 关闭弹窗
                    if (parent && parent.dialog && parent.dialog.layer) {
                        setTimeout(() => {
                            parent.dialog.layer.closeAll();
                        }, 1000);
                    }
                } else {
                    dialog.error('更新失败：' + data.message);
                }
            })
            .catch(error => {
                console.error('Error:', error);
                dialog.error('更新失败：' + error.message);
            });
    }
}

// 页面加载完成后执行
document.addEventListener('DOMContentLoaded', function() {
    console.log('编辑菜单页面加载完成');
    // 创建编辑菜单实例
    const editMenu = new EditMenu();
}); 