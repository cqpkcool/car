// 添加菜单类
class AddMenu {
    constructor() {
        // 初始化配置
        this.config = {
            apiUrls: {
                create: '/api/system/sysmenu/create',
                tree: '/api/system/sysmenu/alltree',
                list: '/api/system/sysmenu/menu'
            }
        };

        // 绑定表单提交事件
        document.getElementById('addMenuForm').addEventListener('submit', this.handleSubmit.bind(this));
        // 绑定菜单类型切换事件
        document.querySelector('select[name="type"]').addEventListener('change', this.handleMenuTypeChange.bind(this));
        // 加载菜单树
        this.loadMenuTree();
        // 初始化表单字段显示
        this.handleMenuTypeChange();
    }

    /**
     * 处理菜单类型切换
     */
    handleMenuTypeChange() {
        const menuType = document.querySelector('select[name="type"]').value;
        const formRows = document.querySelectorAll('.form-table tr');
        
        formRows.forEach(row => {
            const input = row.querySelector('input, select');
            if (!input) return;
            
            const name = input.getAttribute('name');
            
            // 所有类型都需要的字段
            const commonFields = ['parent_id', 'name', 'type', 'sort', 'status'];
            if (commonFields.includes(name)) {
                row.style.display = '';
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
            
            row.style.display = shouldShow ? '' : 'none';
            
            // 清空隐藏字段的值
            if (row.style.display === 'none') {
                input.value = '';
            }
        });
    }

    /**
     * 加载菜单树
     */
    loadMenuTree() {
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
            if (menu.type === 1 || menu.type === 2) {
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

                // 修改前：只有子菜单设置data-parent属性
                // if (level > 0) {
                //     tr.setAttribute('data-parent', menu.parent_id);
                // }

                // 修改后：所有菜单都设置data-parent属性
                const tr = option.parentNode.parentNode;
                tr.setAttribute('data-parent', menu.parent_id || 0); // 始终设置父级菜单ID属性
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
        
        // 发送请求
        fetch(this.config.apiUrls.create, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json;charset=UTF-8'
            },
            body: JSON.stringify(menuData)
        })
            .then(response => response.json())
            .then(data => {
                if (data.code === 0) {
                    // 获取新增菜单的ID（从服务器返回）和父菜单ID
                    const newMenuId = data.data && data.data.id ? data.data.id : null;
                    const parentId = menuData.parent_id;
                    
                    // 关闭弹窗并刷新父窗口的菜单列表
                    const parent = window.parent;
                    
                    // 先尝试调用onBackClick方法
                    if (typeof parent.onBackClick === 'function') {
                        // 优先传递新菜单ID，如果没有则传递父菜单ID
                        const targetMenuId = newMenuId || parentId;
                        parent.onBackClick(targetMenuId);
                        return;
                    }
                    
                    // 如果没有onBackClick方法，则尝试刷新菜单列表
                    if (parent && parent.menu) {
                        // 设置需要展开的菜单ID
                        const targetMenuId = newMenuId || parentId;
                        if (targetMenuId && targetMenuId !== 0) {
                            parent.expandAfterRefresh = targetMenuId;
                        }
                        parent.menu.loadMenuList();
                    }
                    
                    // 关闭弹窗
                    if (parent && parent.dialog && parent.dialog.layer) {
                        parent.dialog.layer.closeAll();
                    }
                } else {
                    dialog.error('添加失败：' + data.message);
                }
            })
            .catch(error => {
                dialog.error('添加失败：' + error.message);
            });
    }
}

// 页面加载完成后执行
document.addEventListener('DOMContentLoaded', function() {
    // 创建添加菜单实例
    const addMenu = new AddMenu();
}); 