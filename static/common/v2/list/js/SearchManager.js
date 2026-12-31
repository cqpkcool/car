/**
 * 3、搜索管理器类
 * 继承自OperationManager，实现搜索相关功能
 */
class SearchManager extends OperationManager {
    constructor(config) {
        super(config);
    }

    /**
     * 初始化搜索表单
     */
    initSearchForm() {
        if(!this.config.searchConfig){
            return;
        }
        const searchForm = document.querySelector('.search-form');
        const fieldMap = this.config.searchConfig.fieldMap || {};
        searchForm.innerHTML = '';

        const table = document.createElement('table');
        table.className = 'search-form-table';

        Object.entries(fieldMap).forEach(([label, config]) => {
            // 创建表格行
            const row = document.createElement('tr');
            row.className = 'form-row';

            // 创建标签单元格
            const labelCell = document.createElement('td');
            labelCell.className = 'form-label-cell';

            // 添加标签
            const labelElement = document.createElement('label');
            labelElement.className = 'form-control-label';
            labelElement.textContent = label;
            labelCell.appendChild(labelElement);

            // 创建控件单元格
            const controlCell = document.createElement('td');
            controlCell.className = 'form-control-cell';

            // 添加行到表格
            row.appendChild(labelCell);
            row.appendChild(controlCell);
            table.appendChild(row);

            // 根据类型创建不同的输入控件
            switch (config.type) {
                case 'text':
                    this.createTextInput(controlCell, config);
                    break;
                case 'select':
                    this.createSelectInput(controlCell, config);
                    break;
                case 'multiSelect':
                    this.createMultiSelectInput(controlCell, config);
                    break;
                case 'date':
                    // 检查是否有日期范围
                    if (config['至']) {
                        this.createDateRangeInput(controlCell, config);
                    } else {
                        this.createDateInput(controlCell, config);
                    }
                    break;
                case 'datetime':
                    this.createDateTimeInput(controlCell, config);
                    break;
                case 'daterange':
                    this.createDateRangeInput(controlCell, config);
                    break;
                case 'number':
                    this.createNumberInput(controlCell, config);
                    break;
                default:
                    this.createTextInput(controlCell, config);
            }
        });

        // 将表格添加到搜索表单容器
        searchForm.appendChild(table);
    }

    /**
     * 创建文本输入框
     * @param {HTMLElement} container 容器元素
     * @param {Object} config 配置对象
     */
    createTextInput(container, config) {
        const input = document.createElement('input');
        input.type = 'text';
        input.className = 'form-control';
        input.name = config.field;
        input.placeholder = `请输入${config.placeholder || ''}`;

        container.appendChild(input);
    }

    /**
     * 创建下拉框
     * @param {HTMLElement} container 容器元素
     * @param {Object} config 配置对象
     */
    createSelectInput(container, config) {
        const selectContainer = document.createElement('div');
        selectContainer.className = 'select-container';

        const select = document.createElement('select');
        select.className = 'form-control';
        select.name = config.field;

        // 添加默认选项
        const defaultOption = document.createElement('option');
        defaultOption.value = '';
        defaultOption.textContent = '请选择';
        select.appendChild(defaultOption);

        // 添加选项
        if (config.options && Array.isArray(config.options)) {
            config.options.forEach(option => {
                const optionElement = document.createElement('option');
                optionElement.value = option.value;
                optionElement.textContent = option.label;
                select.appendChild(optionElement);
            });
        }

        selectContainer.appendChild(select);
        container.appendChild(selectContainer);
    }

    /**
     * 创建多选下拉框
     * @param {HTMLElement} container 容器元素
     * @param {Object} config 配置对象
     */
    createMultiSelectInput(container, config) {
        // 创建多选下拉框容器
        const multiSelectContainer = document.createElement('div');
        multiSelectContainer.className = 'multi-select-container';

        // 创建输入框
        const input = document.createElement('input');
        input.type = 'text';
        input.className = 'form-control multi-select-input';
        input.name = config.field;
        input.readOnly = true;
        input.placeholder = config.description || '请选择';

        // 创建下拉菜单
        const dropdown = document.createElement('div');
        dropdown.className = 'multi-select-dropdown';

        // 创建搜索框
        const searchDiv = document.createElement('div');
        searchDiv.className = 'multi-select-search';

        const searchInput = document.createElement('input');
        searchInput.type = 'text';
        searchInput.className = 'form-control';
        searchInput.placeholder = '搜索...';

        searchDiv.appendChild(searchInput);
        dropdown.appendChild(searchDiv);

        // 添加全选/全取消按钮区域
        const actionButtonsDiv = document.createElement('div');
        actionButtonsDiv.className = 'multi-select-actions';

        const selectAllBtn = document.createElement('button');
        selectAllBtn.type = 'button';
        selectAllBtn.className = 'btn select-all-btn';
        selectAllBtn.textContent = '全选';
        selectAllBtn.addEventListener('click', (e) => {
            // 获取所有选项并全部选中
            const options = multiSelectContainer.querySelectorAll('.multi-select-option');
            options.forEach(option => {
                const checkbox = option.querySelector('input[type="checkbox"]');
                if (checkbox && !checkbox.checked) {
                    checkbox.checked = true;
                    option.classList.add('selected');
                }
            });
            // 更新选中状态
            this.updateMultiSelectValue(multiSelectContainer);
            e.stopPropagation();
        });

        const clearAllBtn = document.createElement('button');
        clearAllBtn.type = 'button';
        clearAllBtn.className = 'btn clear-all-btn';
        clearAllBtn.textContent = '全取消';
        clearAllBtn.addEventListener('click', (e) => {
            // 获取所有选项并全部取消选中
            const options = multiSelectContainer.querySelectorAll('.multi-select-option');
            options.forEach(option => {
                const checkbox = option.querySelector('input[type="checkbox"]');
                if (checkbox && checkbox.checked) {
                    checkbox.checked = false;
                    option.classList.remove('selected');
                }
            });
            // 更新选中状态
            this.updateMultiSelectValue(multiSelectContainer);
            e.stopPropagation();
        });

        actionButtonsDiv.appendChild(selectAllBtn);
        actionButtonsDiv.appendChild(clearAllBtn);
        dropdown.appendChild(actionButtonsDiv);

        // 创建选项列表
        const optionsList = document.createElement('ul');
        optionsList.className = 'multi-select-options';

        // 添加选项
        if (config.options && Array.isArray(config.options)) {
            config.options.forEach(option => {
                const optionItem = document.createElement('li');
                optionItem.className = 'multi-select-option';
                optionItem.dataset.value = option.value;
                optionItem.dataset.label = option.label;

                const checkbox = document.createElement('input');
                checkbox.type = 'checkbox';
                checkbox.value = option.value;
                checkbox.dataset.label = option.label;

                const label = document.createElement('span');
                label.textContent = option.label;

                optionItem.appendChild(checkbox);
                optionItem.appendChild(label);
                optionsList.appendChild(optionItem);

                // 点击选项时切换选中状态
                optionItem.addEventListener('click', (e) => {
                    checkbox.checked = !checkbox.checked;
                    optionItem.classList.toggle('selected', checkbox.checked);
                    this.updateMultiSelectValue(multiSelectContainer);
                    e.stopPropagation();
                });
            });
        }

        dropdown.appendChild(optionsList);

        // 创建已选标签区域
        const tagsContainer = document.createElement('div');
        tagsContainer.className = 'multi-select-tags';

        // 组装多选下拉框
        multiSelectContainer.appendChild(input);
        multiSelectContainer.appendChild(dropdown);
        multiSelectContainer.appendChild(tagsContainer);
        container.appendChild(multiSelectContainer);

        // 为输入框添加点击事件，显示/隐藏下拉菜单
        input.addEventListener('click', () => {
            dropdown.classList.toggle('show');
        });

        // 点击外部时关闭下拉菜单
        document.addEventListener('click', (e) => {
            if (!multiSelectContainer.contains(e.target)) {
                dropdown.classList.remove('show');
            }
        });

        // 搜索功能
        searchInput.addEventListener('input', (e) => {
            const searchText = e.target.value.toLowerCase();
            const options = optionsList.querySelectorAll('li');

            options.forEach(option => {
                const label = option.querySelector('span').textContent.toLowerCase();
                if (label.includes(searchText)) {
                    option.style.display = '';
                } else {
                    option.style.display = 'none';
                }
            });
        });
    }

    /**
     * 更新多选下拉框的值
     * @param {HTMLElement} container 容器元素
     */
    updateMultiSelectValue(container) {
        const tagsContainer = container.querySelector('.multi-select-tags');
        const input = container.querySelector('.multi-select-input');
        const checkboxes = container.querySelectorAll('input[type="checkbox"]:checked');
        const values = [];

        // 清空标签容器
        tagsContainer.innerHTML = '';

        // 更新选项的选中状态样式
        const options = container.querySelectorAll('.multi-select-option');
        options.forEach(option => {
            const checkbox = option.querySelector('input[type="checkbox"]');
            option.classList.toggle('selected', checkbox.checked);
        });

        // 添加新标签
        checkboxes.forEach(checkbox => {
            values.push(checkbox.value);

            const tag = document.createElement('div');
            tag.className = 'multi-select-tag';
            tag.textContent = checkbox.dataset.label;

            const removeBtn = document.createElement('span');
            removeBtn.className = 'multi-select-tag-remove';
            removeBtn.textContent = '×';
            removeBtn.addEventListener('click', (e) => {
                // 找到对应的checkbox并取消选中
                const optionItem = container.querySelector(`.multi-select-option[data-value="${checkbox.value}"]`);
                if (optionItem) {
                    const cb = optionItem.querySelector('input[type="checkbox"]');
                    cb.checked = false;
                    optionItem.classList.remove('selected');
                }
                this.updateMultiSelectValue(container);
                e.stopPropagation();
            });

            tag.appendChild(removeBtn);
            tagsContainer.appendChild(tag);
        });

        // 更新隐藏输入框的值
        input.dataset.value = values.join(',');

        // 更新显示文本
        if (values.length > 0) {
            input.value = `已选择 ${values.length} 项`;
        } else {
            input.value = '';
            input.placeholder = input.placeholder;
        }
    }

    /**
     * 创建日期输入框
     * @param {HTMLElement} container 容器元素
     * @param {Object} config 配置对象
     */
    createDateInput(container, config) {
        const datePickerContainer = document.createElement('div');
        datePickerContainer.className = 'date-picker-container';

        const input = document.createElement('input');
        Object.assign(input, {
            type: 'text',
            className: 'form-control',
            name: config.field,
            placeholder: '请选择日期',
            readOnly: true
        });

        const calendar = document.createElement('div');
        calendar.className = 'date-picker-calendar';

        datePickerContainer.appendChild(input);
        datePickerContainer.appendChild(calendar);
        container.appendChild(datePickerContainer);

        input.addEventListener('click', () => this.showDatePicker(input, calendar));

        document.addEventListener('click', (e) => {
            if (!datePickerContainer.contains(e.target)) {
                calendar.classList.remove('show');
            }
        });
    }

    /**
     * 显示日期选择器
     * @param {HTMLElement} input 输入框元素
     * @param {HTMLElement} calendar 日历元素
     */
    showDatePicker(input, calendar) {
        calendar.classList.add('show');
        let currentDate = input.value ? new Date(input.value) : new Date();
        this.renderCalendar(calendar, currentDate, input);
    }

    /**
     * 渲染日历
     * @param {HTMLElement} calendar 日历元素
     * @param {Date} date 当前日期
     * @param {HTMLElement} input 输入框元素
     */
    renderCalendar(calendar, date, input) {
        const year = date.getFullYear();
        const month = date.getMonth();
        const today = new Date();

        calendar.innerHTML = `
            <div class="date-picker-header">
                <button type="button" class="btn">←</button>
                <span>${year}年${month + 1}月</span>
                <button type="button" class="btn">→</button>
            </div>
            <div class="date-picker-days">
                ${['日', '一', '二', '三', '四', '五', '六'].map(day => 
                    `<div class="date-picker-day weekday">${day}</div>`
                ).join('')}
            </div>
        `;

        const daysGrid = calendar.querySelector('.date-picker-days');
        const firstDay = new Date(year, month, 1).getDay();
        const daysInMonth = new Date(year, month + 1, 0).getDate();
        const prevMonthDays = new Date(year, month, 0).getDate();

        // 添加上个月的日期
        for (let i = 0; i < firstDay; i++) {
            const dayElement = document.createElement('div');
            dayElement.className = 'date-picker-day prev-month';
            dayElement.textContent = prevMonthDays - firstDay + i + 1;
            dayElement.style.opacity = '0.5';
            daysGrid.appendChild(dayElement);
        }

        // 添加当前月的日期
        for (let i = 1; i <= daysInMonth; i++) {
            const dayElement = document.createElement('div');
            dayElement.className = 'date-picker-day';
            dayElement.textContent = i;

            if (year === today.getFullYear() && month === today.getMonth() && i === today.getDate()) {
                dayElement.classList.add('today');
            }

            if (input.value) {
                const selectedDate = new Date(input.value);
                if (year === selectedDate.getFullYear() && month === selectedDate.getMonth() && i === selectedDate.getDate()) {
                    dayElement.classList.add('selected');
                }
            }

            dayElement.addEventListener('click', () => {
                const selectedDate = new Date(year, month, i);
                input.value = this.formatDate(selectedDate);
                calendar.classList.remove('show');
                daysGrid.querySelectorAll('.date-picker-day.selected').forEach(day => day.classList.remove('selected'));
                dayElement.classList.add('selected');
            });

            daysGrid.appendChild(dayElement);
        }

        // 添加下个月的日期
        const totalCells = 42;
        const nextMonthDays = totalCells - firstDay - daysInMonth;
        for (let i = 1; i <= nextMonthDays; i++) {
            const dayElement = document.createElement('div');
            dayElement.className = 'date-picker-day next-month';
            dayElement.textContent = i;
            dayElement.style.opacity = '0.5';
            daysGrid.appendChild(dayElement);
        }

        // 添加月份切换事件
        const [prevBtn, nextBtn] = calendar.querySelectorAll('.date-picker-header button');
        prevBtn.addEventListener('click', (e) => {
            this.renderCalendar(calendar, new Date(year, month - 1, 1), input);
            e.stopPropagation();
        });
        nextBtn.addEventListener('click', (e) => {
            this.renderCalendar(calendar, new Date(year, month + 1, 1), input);
            e.stopPropagation();
        });
    }

    /**
     * 创建日期范围输入框
     * @param {HTMLElement} container 容器元素
     * @param {Object} config 配置对象
     */
    createDateRangeInput(container, config) {
        const dateRangeContainer = document.createElement('div');
        dateRangeContainer.className = 'date-range-container';

        const startDateContainer = document.createElement('div');
        startDateContainer.className = 'date-picker-container';

        const startInput = document.createElement('input');
        Object.assign(startInput, {
            type: 'text',
            className: 'form-control',
            name: config.field,
            placeholder: '开始日期',
            readOnly: true
        });

        const startCalendar = document.createElement('div');
        startCalendar.className = 'date-picker-calendar';

        startDateContainer.appendChild(startInput);
        startDateContainer.appendChild(startCalendar);

        const separator = document.createElement('span');
        separator.textContent = '至';

        const endDateContainer = document.createElement('div');
        endDateContainer.className = 'date-picker-container';

        const endInput = document.createElement('input');
        Object.assign(endInput, {
            type: 'text',
            className: 'form-control',
            name: config['至'].field,
            placeholder: '结束日期',
            readOnly: true
        });

        const endCalendar = document.createElement('div');
        endCalendar.className = 'date-picker-calendar';

        endDateContainer.appendChild(endInput);
        endDateContainer.appendChild(endCalendar);

        dateRangeContainer.appendChild(startDateContainer);
        dateRangeContainer.appendChild(separator);
        dateRangeContainer.appendChild(endDateContainer);
        container.appendChild(dateRangeContainer);

        startInput.addEventListener('click', () => this.showDatePicker(startInput, startCalendar));
        endInput.addEventListener('click', () => this.showDatePicker(endInput, endCalendar));

        document.addEventListener('click', (e) => {
            if (!startDateContainer.contains(e.target)) {
                startCalendar.classList.remove('show');
            }
            if (!endDateContainer.contains(e.target)) {
                endCalendar.classList.remove('show');
            }
        });
    }

    /**
     * 创建日期时间输入框
     * @param {HTMLElement} container 容器元素
     * @param {Object} config 配置对象
     */
    createDateTimeInput(container, config) {
        this.createDateInput(container, config);
    }

    /**
     * 创建数字输入框
     * @param {HTMLElement} container 容器元素
     * @param {Object} config 配置对象
     */
    createNumberInput(container, config) {
        const input = document.createElement('input');
        Object.assign(input, {
            type: 'number',
            className: 'form-control',
            name: config.field,
            placeholder: `请输入${config.placeholder || ''}`,
            min: config.min,
            max: config.max
        });
        container.appendChild(input);
    }

    /**
     * 格式化日期
     * @param {Date} date 日期对象
     * @returns {string} 格式化后的日期字符串
     */
    formatDate(date) {
        return date.toISOString().split('T')[0];
    }

    /**
     * 执行搜索
     */
    search() {
        // 收集搜索表单中的值
        const searchForm = document.querySelector('.search-form');
        const inputs = searchForm.querySelectorAll('input, select');

        this.searchParams = {};

        inputs.forEach(input => {
            if (input.name) {
                if (input.type === 'checkbox') {
                    if (input.checked) {
                        this.searchParams[input.name] = input.value;
                    }
                } else if (input.dataset.value) {
                    // 多选下拉框
                    this.searchParams[input.name] = input.dataset.value;
                } else if (input.value) {
                    this.searchParams[input.name] = input.value;
                }
            }
        });

        // 重置为第一页
        this.currentPage = 1;

        // 加载数据
        this.loadData();
    }

    /**
     * 重置搜索条件
     */
    resetSearch() {
        const searchForm = document.querySelector('.search-form');
        const inputs = searchForm.querySelectorAll('input, select');

        inputs.forEach(input => {
            if (input.type === 'checkbox') {
                input.checked = false;
            } else {
                input.value = '';
            }

            // 重置多选下拉框
            if (input.classList.contains('multi-select-input')) {
                input.dataset.value = '';
                const container = input.closest('.multi-select-container');
                if (container) {
                    const checkboxes = container.querySelectorAll('input[type="checkbox"]');
                    checkboxes.forEach(cb => cb.checked = false);
                    container.querySelector('.multi-select-tags').innerHTML = '';
                }
            }
        });

        this.searchParams = {};
        this.currentPage = 1;
        this.loadData();
    }
} 