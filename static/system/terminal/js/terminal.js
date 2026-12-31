// 页面加载完成后执行
document.addEventListener('DOMContentLoaded', function() {
    // 加载终端列表
    loadTerminalList();
    // 初始化菜单点击事件
    initMenuEvents();
});

// 加载终端列表
function loadTerminalList() {
    // 模拟数据，实际应该从后端API获取
    const terminals = [
        {
            id: '1657',
            name: 'TERM1657',
            company: '上步南营业厅',
            size: '1440*900',
            location: 'unknown'
        },
        {
            id: '1658',
            name: 'TERM1658',
            company: '上步南营业厅',
            size: '1440*900',
            location: 'unknown'
        },
        {
            id: '1625',
            name: 'TERM1625',
            company: '福田支行',
            size: '',
            location: 'unknown'
        },
        {
            id: '1623',
            name: 'TERM1623',
            company: '中国银行',
            size: '1440*900',
            location: 'unknown'
        }
    ];

    renderTerminalList(terminals);
}

// 渲染终端列表
function renderTerminalList(terminals) {
    const tbody = document.getElementById('terminalList');
    tbody.innerHTML = '';

    terminals.forEach(terminal => {
        const tr = document.createElement('tr');
        
        // 编号
        const tdId = document.createElement('td');
        tdId.textContent = terminal.id;
        tr.appendChild(tdId);
        
        // 简称
        const tdName = document.createElement('td');
        tdName.textContent = terminal.name;
        tr.appendChild(tdName);
        
        // 所属公司
        const tdCompany = document.createElement('td');
        tdCompany.textContent = terminal.company;
        tr.appendChild(tdCompany);
        
        // 显示尺寸
        const tdSize = document.createElement('td');
        tdSize.textContent = terminal.size || '';
        tr.appendChild(tdSize);
        
        // 终端位置
        const tdLocation = document.createElement('td');
        tdLocation.textContent = terminal.location;
        tr.appendChild(tdLocation);

        tbody.appendChild(tr);
    });
}

// 初始化菜单点击事件
function initMenuEvents() {
    const menuItems = document.querySelectorAll('.menu-item');
    
    menuItems.forEach(item => {
        item.addEventListener('click', function() {
            // 移除其他菜单项的active类
            menuItems.forEach(i => i.classList.remove('active'));
            // 为当前点击的菜单项添加active类
            this.classList.add('active');
            
            // 获取菜单项文本
            const menuText = this.querySelector('span').textContent;
            
            // 更新标题
            document.querySelector('.header h2').textContent = menuText;
        });
    });
}

// 选择终端按钮点击事件
document.querySelector('.btn-finish').addEventListener('click', function() {
    // 获取选中的行
    const selectedRow = document.querySelector('.terminal-list tr.selected');
    if (selectedRow) {
        const terminalId = selectedRow.cells[0].textContent;
        const terminalName = selectedRow.cells[1].textContent;
        alert(`已选择终端：${terminalName} (${terminalId})`);
    } else {
        alert('请先选择一个终端');
    }
});

// 为表格行添加点击事件
document.querySelector('.terminal-list').addEventListener('click', function(e) {
    const tr = e.target.closest('tr');
    if (tr && tr.parentElement.tagName === 'TBODY') {
        // 移除其他行的选中状态
        document.querySelectorAll('.terminal-list tbody tr').forEach(row => {
            row.classList.remove('selected');
        });
        // 为当前行添加选中状态
        tr.classList.add('selected');
    }
}); 