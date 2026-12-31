/**
 * 数据管理系统
 * 根据config配置动态渲染页面
 * 完全使用原生JavaScript，不依赖任何第三方库
 */
class DataManager {
    constructor(config) {
        // 初始化配置
        this.config = config;
        this.searchParams = {};
        this.tableData = [];
        this.currentPage = config.pagination.currentPage || 1;
        this.pageSize = config.pagination.pageSize || 10;
        this.totalRecords = 0;
        this.sortField = '';
        this.sortOrder = '';
        this.selectedRows = [];

        // 确保分页配置存在
        if (!this.config.pagination) {
            this.config.pagination = {};
        }

        // 设置默认的页面大小选项
        if (!this.config.pagination.pageSizeOptions || !Array.isArray(this.config.pagination.pageSizeOptions)) {
            this.config.pagination.pageSizeOptions = [30, 40, 50, 100];
        }

        this.init();
    }

    setOperation(operation){
        this.operation = operation;
    }

    /**
     * 1. 初始化应用
     */
    init() {
        // 初始化各个组件
        this.initOperationButtons();
        this.initSearchForm();
        this.initTable();
        this.initPagination();
        this.initEventListeners();
        this.initSplitter();

        // 加载初始数据
        this.loadData();
    }

    /**
     * 2. 根据config.operation配置渲染操作按钮
     */
    initOperationButtons() {
        const operationArea = document.getElementById('operationArea');
        const buttons = this.config.operation.buttons || [];

        // 清空现有内容
        operationArea.innerHTML = '';

        // 根据配置添加按钮
        buttons.forEach(button => {
            const btn = document.createElement('button');
            btn.className = 'btn primary-btn';
            btn.innerHTML = `${button.icon} ${button.text}`;
            btn.dataset.url = button.url;
            btn.dataset.method = button.method;

            btn.addEventListener('click', (e) => {
                // 执行按钮点击前的回调
                if (typeof button.before === 'function') {
                    const beforeResult = button.before({});
                    if (beforeResult === false) return;
                }

                // 按照按钮配置执行对应的操作
                this.executeButtonAction(button,btn);
            });

            operationArea.appendChild(btn);
        });

        // 设置对齐方式
        operationArea.style.justifyContent = this.config.operation.align || 'left';
    }

    /**
     * 下载文件
     * @param {Blob} blob 文件数据
     * @param {string} filename 文件名
     */
    downloadFile(blob, filename) {
        const url = window.URL.createObjectURL(blob);
        const a = document.createElement('a');
        a.style.display = 'none';
        a.href = url;
        a.download = filename;
        document.body.appendChild(a);
        a.click();
        window.URL.revokeObjectURL(url);
        document.body.removeChild(a);
    }

    /**
     * 导入Excel文件
     * @param {Object} button 按钮配置
     * @param {HTMLElement} btn 按钮DOM元素
     */
    importToExcel(button, btn) {
        // 创建文件输入元素
        const fileInput = document.createElement('input');
        fileInput.type = 'file';
        fileInput.accept = '.xlsx, .xls';
        fileInput.style.display = 'none';
        document.body.appendChild(fileInput);

        // 点击文件选择器
        fileInput.click();

        // 监听文件选择事件
        fileInput.addEventListener('change', (e) => {
            if (fileInput.files.length === 0) {
                document.body.removeChild(fileInput);
                return;
            }

            // 获取选择的文件
            const file = fileInput.files[0];
            
            // 创建FormData对象
            const formData = new FormData();
            formData.append('file', file);
            
            // 设置按钮加载状态
            this.setButtonLoading(btn, true);
            
            // 显示进度提示
            const dialog = window.dialog || { 
                success: (msg) => alert(msg), 
                error: (msg) => alert(msg), 
                confirm: (msg, callback) => { if (confirm(msg)) callback(); } 
            };
            
            // 发送上传请求
            fetch(button.url, {
                method: button.method || 'POST',
                body: formData
            })
            .then(response => {
                if (!response.ok) throw new Error('导入失败');
                return response.json();
            })
            .then(result => {
                // 处理上传成功
                dialog.success('导入成功');
                // 刷新数据
                this.loadData();
            })
            .catch(error => {
                // 处理上传失败
                dialog.error('导入失败：' + (error.message || '请检查文件格式是否正确'));
                console.error('导入错误:', error);
            })
            .finally(() => {
                // 恢复按钮状态
                this.setButtonLoading(btn, false);
                // 移除文件输入元素
                document.body.removeChild(fileInput);
            });
        });
    }

    exportToExcel(button,btn, data) {
        this.setButtonLoading(btn, true);
        fetch(button.url, {
            method: button.method,
            headers: {
                'Content-Type': 'application/json;charset=UTF-8'
            },
            body: JSON.stringify(data)
        })
            .then(response => {
                if (!response.ok) throw new Error('导出失败');
                return response.blob();
            })
            .then(blob => {
                this.downloadFile(blob, this.config.title+'.xlsx');
            })
            .catch(error => {
                dialog.error('导出失败，请稍后重试');
            })
            .finally(() => {
                this.setButtonLoading(btn, false);
            });
    }

    /**
     * 2.1 执行按钮操作
     */
    executeButtonAction(button,btn) {
        // 获取选中的行数据
        const selectedData = this.getSelectedRows();
        // 根据按钮类型执行不同操作
        switch(button.operation) {
            case 'add':
                this.operation.add(button);
                return;
            case 'detail':
                if (selectedData.length !== 1) {
                    alert('请选择一条记录进行查看');
                    return;
                }
                this.operation.detail(button,selectedData[0]);
                break;
            case 'edit':
                if (selectedData.length !== 1) {
                    alert('请选择一条记录进行修改');
                    return;
                }
                this.operation.edit(button,selectedData[0]);
                return;
            case 'delete':
                if (selectedData.length === 0) {
                    alert('请至少选择一条记录进行删除');
                    return;
                }
                if (confirm(`确定要删除选中的 ${selectedData.length} 条记录吗？`)) {
                    this.sendRequest(button.api.url + selectedData[0].id, button.api.method, null)
                        .then(response => {
                            this.loadData(); // 重新加载数据
                        }).catch(error => {
                            alert('失败: ' + error.message);
                        });
                }
                break;
            case 'export':
                const params = {
                    pageSize: this.pageSize,
                    page: this.currentPage,
                    searchCondition: this.searchParams
                };
                this.exportToExcel(button, btn,params);
                break;
            case 'import':
                this.importToExcel(button, btn);
                break;
            case 'refresh':
                this.loadData();
                break;
            default:
                console.log(`执行${button.text}操作`);
        }
    }

    operaterButtonAction(button,btn) {
        // 根据按钮类型执行不同操作
        switch(button.operation) {
            case 'add':
                this.operation.add(button);
                return;
            case 'detail':
                this.operation.detail(button,btn.data);
                break;
            case 'edit':
                this.operation.edit(button,btn.data);
                return;
            case 'delete':
                if (confirm(`确定要删除当前记录吗？`)) {
                    this.sendRequest(button.api.url + btn.data.id, button.api.method,  btn.data)
                        .then(response => {
                            this.loadData(); // 重新加载数据
                        }).catch(error => {
                        alert('失败: ' + error.message);
                    });
                }
                break;
            case 'export':
                const params = {
                    pageSize: this.pageSize,
                    page: this.currentPage,
                    searchCondition: this.searchParams
                };
                this.exportToExcel(button, btn,params);
                break;
            case 'import':
                this.importToExcel(button, btn);
                break;
            case 'refresh':
                this.loadData();
                break;
            default:
                console.log(`执行${button.text}操作`);
        }
    }

    /**
     * 3. 根据config.searchConfig配置生成查询条件
     */
    initSearchForm() {
        const searchForm = document.querySelector('.search-form');
        const fieldMap = this.config.searchConfig.fieldMap || {};

        // 清空现有内容
        searchForm.innerHTML = '';

        // 创建表格
        const table = document.createElement('table');
        table.className = 'search-form-table';

        // 根据fieldMap配置创建搜索条件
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
     * 3.1 创建文本输入框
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
     * 3.2 创建下拉框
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
     * 3.3 创建多选下拉框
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
     * 3.3.1 更新多选下拉框的值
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
     * 3.4 创建日期输入框
     */
    createDateInput(container, config) {
        // 创建日期选择器容器
        const datePickerContainer = document.createElement('div');
        datePickerContainer.className = 'date-picker-container';

        // 创建输入框
        const input = document.createElement('input');
        input.type = 'text';
        input.className = 'form-control';
        input.name = config.field;
        input.placeholder = '请选择日期';
        input.readOnly = true;

        // 创建日历容器
        const calendar = document.createElement('div');
        calendar.className = 'date-picker-calendar';

        datePickerContainer.appendChild(input);
        datePickerContainer.appendChild(calendar);
        container.appendChild(datePickerContainer);

        // 点击输入框显示日历
        input.addEventListener('click', () => {
            this.showDatePicker(input, calendar);
        });

        // 点击外部区域隐藏日历
        document.addEventListener('click', (e) => {
            if (!datePickerContainer.contains(e.target)) {
                calendar.classList.remove('show');
            }
        });
    }

    /**
     * 3.4.1 显示日期选择器
     */
    showDatePicker(input, calendar) {
        // 显示日历
        calendar.classList.add('show');

        // 获取当前日期
        let currentDate = new Date();
        if (input.value) {
            currentDate = new Date(input.value);
        }

        // 渲染日历
        this.renderCalendar(calendar, currentDate, input);
    }

    /**
     * 3.4.2 渲染日历
     */
    renderCalendar(calendar, date, input) {
        const year = date.getFullYear();
        const month = date.getMonth();
        const today = new Date();

        // 清空日历
        calendar.innerHTML = '';

        // 创建日历头部
        const header = document.createElement('div');
        header.className = 'date-picker-header';

        // 上个月按钮
        const prevBtn = document.createElement('button');
        prevBtn.type = 'button';
        prevBtn.className = 'btn';
        prevBtn.textContent = '←';
        prevBtn.addEventListener('click', (e) => {
            this.renderCalendar(calendar, new Date(year, month - 1, 1), input);
            e.stopPropagation();
        });

        // 日期标题
        const title = document.createElement('span');
        title.textContent = `${year}年${month + 1}月`;

        // 下个月按钮
        const nextBtn = document.createElement('button');
        nextBtn.type = 'button';
        nextBtn.className = 'btn';
        nextBtn.textContent = '→';
        nextBtn.addEventListener('click', (e) => {
            this.renderCalendar(calendar, new Date(year, month + 1, 1), input);
            e.stopPropagation();
        });

        header.appendChild(prevBtn);
        header.appendChild(title);
        header.appendChild(nextBtn);
        calendar.appendChild(header);

        // 创建日历天数网格
        const daysGrid = document.createElement('div');
        daysGrid.className = 'date-picker-days';

        // 添加星期标题
        const weekdays = ['日', '一', '二', '三', '四', '五', '六'];
        weekdays.forEach(day => {
            const dayElement = document.createElement('div');
            dayElement.className = 'date-picker-day weekday';
            dayElement.textContent = day;
            daysGrid.appendChild(dayElement);
        });

        // 计算月份的第一天是星期几
        const firstDay = new Date(year, month, 1).getDay();

        // 计算月份有多少天
        const daysInMonth = new Date(year, month + 1, 0).getDate();

        // 前一个月的天数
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

            // 标记今天
            if (year === today.getFullYear() && month === today.getMonth() && i === today.getDate()) {
                dayElement.classList.add('today');
            }

            // 标记选中的日期
            if (input.value) {
                const selectedDate = new Date(input.value);
                if (year === selectedDate.getFullYear() && month === selectedDate.getMonth() && i === selectedDate.getDate()) {
                    dayElement.classList.add('selected');
                }
            }

            // 点击日期时更新输入框的值
            dayElement.addEventListener('click', () => {
                const selectedDate = new Date(year, month, i);
                input.value = this.formatDate(selectedDate);
                calendar.classList.remove('show');

                // 更新日历中的选中状态
                const selectedDays = calendar.querySelectorAll('.date-picker-day.selected');
                selectedDays.forEach(day => day.classList.remove('selected'));
                dayElement.classList.add('selected');
            });

            daysGrid.appendChild(dayElement);
        }

        // 计算需要添加的下个月的天数
        const totalCells = 42; // 6行7列
        const nextMonthDays = totalCells - firstDay - daysInMonth;

        // 添加下个月的日期
        for (let i = 1; i <= nextMonthDays; i++) {
            const dayElement = document.createElement('div');
            dayElement.className = 'date-picker-day next-month';
            dayElement.textContent = i;
            dayElement.style.opacity = '0.5';
            daysGrid.appendChild(dayElement);
        }

        calendar.appendChild(daysGrid);
    }

    /**
     * 3.5 创建日期范围输入框
     */
    createDateRangeInput(container, config) {
        // 创建日期范围容器
        const dateRangeContainer = document.createElement('div');
        dateRangeContainer.className = 'date-range-container';

        // 创建开始日期选择器
        const startDateContainer = document.createElement('div');
        startDateContainer.className = 'date-picker-container';

        const startInput = document.createElement('input');
        startInput.type = 'text';
        startInput.className = 'form-control';
        startInput.name = config.field;
        startInput.placeholder = '开始日期';
        startInput.readOnly = true;

        const startCalendar = document.createElement('div');
        startCalendar.className = 'date-picker-calendar';

        startDateContainer.appendChild(startInput);
        startDateContainer.appendChild(startCalendar);

        // 创建分隔符
        const separator = document.createElement('span');
        separator.textContent = '至';

        // 创建结束日期选择器
        const endDateContainer = document.createElement('div');
        endDateContainer.className = 'date-picker-container';

        const endInput = document.createElement('input');
        endInput.type = 'text';
        endInput.className = 'form-control';
        endInput.name = config['至'].field;
        endInput.placeholder = '结束日期';
        endInput.readOnly = true;

        const endCalendar = document.createElement('div');
        endCalendar.className = 'date-picker-calendar';

        endDateContainer.appendChild(endInput);
        endDateContainer.appendChild(endCalendar);

        // 组装日期范围选择器
        dateRangeContainer.appendChild(startDateContainer);
        dateRangeContainer.appendChild(separator);
        dateRangeContainer.appendChild(endDateContainer);

        container.appendChild(dateRangeContainer);

        // 为开始日期输入框添加点击事件
        startInput.addEventListener('click', () => {
            this.showDatePicker(startInput, startCalendar);
        });

        // 为结束日期输入框添加点击事件
        endInput.addEventListener('click', () => {
            this.showDatePicker(endInput, endCalendar);
        });

        // 点击外部区域隐藏日历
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
     * 3.6 创建日期时间输入框
     */
    createDateTimeInput(container, config) {
        // 时间选择器的实现类似于日期选择器，但增加时间选择功能
        // 这里简化为普通的日期输入框
        this.createDateInput(container, config);
    }

    /**
     * 3.7 创建数字输入框
     */
    createNumberInput(container, config) {
        const input = document.createElement('input');
        input.type = 'number';
        input.className = 'form-control';
        input.name = config.field;
        input.placeholder = `请输入${config.placeholder || ''}`;

        // 如果有最小值和最大值限制
        if (config.min !== undefined) {
            input.min = config.min;
        }
        if (config.max !== undefined) {
            input.max = config.max;
        }

        container.appendChild(input);
    }

    /**
     * 3.8 格式化日期
     */
    formatDate(date) {
        const year = date.getFullYear();
        const month = String(date.getMonth() + 1).padStart(2, '0');
        const day = String(date.getDate()).padStart(2, '0');
        return `${year}-${month}-${day}`;
    }

    /**
     * 4. 根据config.table配置初始化表格
     */
    initTable() {
        const tableContainer = document.getElementById('dataTable');

        // 清空表格容器
        tableContainer.innerHTML = '';

        // 创建表格
        const table = document.createElement('table');
        table.className = 'table';

        // 计算表格总宽度（可见列的宽度总和）
        let totalWidth = 0;
        const columns = this.config.table.columns || [];
        columns.forEach(column => {
            if (column.visible !== false) {
                totalWidth += column.width || 100; // 如果没有设置宽度，默认为100px
            }
        });

        // 设置表格宽度
        if (totalWidth > 0) {
            table.style.width = totalWidth + 'px';
        } else {
            table.style.width = '100%';
        }

        // 创建表头容器
        const thead = document.createElement('thead');

        // 创建表体容器
        const tbody = document.createElement('tbody');
        tbody.id = 'tableBody';

        // 将表头和表体添加到表格
        table.appendChild(thead);
        table.appendChild(tbody);

        // 将表格添加到容器
        tableContainer.appendChild(table);

        // 渲染表头
        this.renderTableHeader(thead);
    }

    /**
     * 4.1 渲染表头
     */
    renderTableHeader(thead) {
        // 清空表头
        thead.innerHTML = '';

        // 创建表头行
        const headerRow = document.createElement('tr');

        // 获取表格列配置
        const columns = this.config.table.columns || [];

        // 渲染表头
        columns.forEach(column => {
            if (column.checkbox) {
                // 复选框列
                const th = document.createElement('th');
                th.style.width = column.width + 'px';

                const checkbox = document.createElement('input');
                checkbox.type = 'checkbox';
                checkbox.className = 'select-all-checkbox';

                // 全选/全不选事件
                checkbox.addEventListener('change', (e) => {
                    const isChecked = e.target.checked;
                    const checkboxes = document.querySelectorAll('tbody .row-checkbox');

                    checkboxes.forEach(cb => {
                        cb.checked = isChecked;
                    });

                    // 更新选中行
                    this.updateSelectedRows();
                });

                th.appendChild(checkbox);

                // 添加列宽调整手柄（复选框列也可以调整宽度）
                const resizeHandle = document.createElement('div');
                resizeHandle.className = 'resize-handle';
                th.appendChild(resizeHandle);

                headerRow.appendChild(th);
            } else if (column.visible !== false) {
                // 普通列，但只渲染可见的列
                const th = document.createElement('th');
                th.textContent = column.title || '';
                th.style.width = column.width + 'px';
                th.style.textAlign = column.align || 'left';

                // 如果支持排序
                if (column.sortable) {
                    th.classList.add('sortable');
                    th.dataset.field = column.field;

                    // 添加排序图标
                    const sortIcon = document.createElement('span');
                    sortIcon.className = 'sort-icon';
                    sortIcon.innerHTML = '↕';
                    th.appendChild(sortIcon);

                    // 点击表头排序
                    th.addEventListener('click', () => {
                        this.handleSort(column.field);
                    });
                }

                // 添加列宽调整手柄（最后一列不添加）
                const resizeHandle = document.createElement('div');
                resizeHandle.className = 'resize-handle';
                th.appendChild(resizeHandle);

                headerRow.appendChild(th);
            }
        });

        thead.appendChild(headerRow);

        // 初始化列宽调整功能
        this.initColumnResize();
    }

    /**
     * 4.1.1 初始化列宽调整功能
     */
    initColumnResize() {
        const table = document.querySelector('.table');
        const ths = table.querySelectorAll('th');
        const resizeHandles = table.querySelectorAll('.resize-handle');

        // 保存这些函数的引用，以便以后能够移除它们
        this.onMouseMove = this.onMouseMove || this.createMouseMoveHandler();
        this.onMouseUp = this.onMouseUp || this.createMouseUpHandler();

        // 移除任何可能存在的旧事件监听器
        document.removeEventListener('mousemove', this.onMouseMove);
        document.removeEventListener('mouseup', this.onMouseUp);

        // 重新添加事件监听器
        document.addEventListener('mousemove', this.onMouseMove);
        document.addEventListener('mouseup', this.onMouseUp);

        // 为每个调整手柄添加事件
        resizeHandles.forEach(handle => {
            // 移除可能存在的旧事件监听器以避免重复
            handle.removeEventListener('mousedown', this.handleMouseDown);

            // 添加鼠标按下事件监听器
            handle.addEventListener('mousedown', this.handleMouseDown = (e) => {
                this.isResizing = true;
                this.currentTh = handle.parentElement;
                this.startX = e.clientX;
                this.startWidth = this.currentTh.offsetWidth;

                // 添加活动状态样式
                handle.classList.add('active');

                // 创建调整指示线
                this.createResizeGuide(table, this.currentTh);

                // 防止文本选择
                document.body.style.userSelect = 'none';

                // 阻止事件冒泡，避免触发表头点击排序
                e.stopPropagation();
            });
        });
    }

    /**
     * 4.1.2 创建鼠标移动事件处理器
     */
    createMouseMoveHandler() {
        return (e) => {
            if (!this.isResizing) return;

            // 计算新宽度：当前宽度 + 鼠标移动的距离
            const delta = e.clientX - this.startX;
            const newWidth = Math.max(30, this.startWidth + delta);

            // 更新调整指示线位置
            if (this.resizeGuide) {
                const tableRect = document.querySelector('.table').getBoundingClientRect();
                const thRect = this.currentTh.getBoundingClientRect();
                const left = thRect.right - tableRect.left + delta;
                this.resizeGuide.style.left = `${left}px`;
            }
        };
    }

    /**
     * 4.1.3 创建鼠标松开事件处理器
     */
    createMouseUpHandler() {
        return () => {
            if (!this.isResizing) return;

            // 如果存在调整指示线，获取其位置并计算新宽度
            if (this.resizeGuide) {
                const tableRect = document.querySelector('.table').getBoundingClientRect();
                const thRect = this.currentTh.getBoundingClientRect();
                const guideLeft = parseInt(this.resizeGuide.style.left);
                const newWidth = guideLeft - (thRect.left - tableRect.left);

                // 设置列宽
                if (newWidth >= 30) {
                    this.currentTh.style.width = `${newWidth}px`;

                    // 保存列宽到配置
                    const ths = document.querySelectorAll('.table th');
                    const index = Array.from(ths).indexOf(this.currentTh);
                    if (index >= 0 && this.config.table.columns[index]) {
                        this.config.table.columns[index].width = newWidth;
                    }
                }

                // 移除调整指示线
                this.resizeGuide.remove();
                this.resizeGuide = null;
            }

            // 移除活动状态样式
            document.querySelectorAll('.resize-handle.active').forEach(handle => {
                handle.classList.remove('active');
            });

            // 重置状态
            this.isResizing = false;
            this.currentTh = null;

            // 恢复文本选择
            document.body.style.userSelect = '';
        };
    }

    /**
     * 4.1.4 创建列宽调整指示线
     */
    createResizeGuide(table, th) {
        // 移除可能存在的旧调整指示线
        if (this.resizeGuide) {
            this.resizeGuide.remove();
        }

        // 创建新的调整指示线
        this.resizeGuide = document.createElement('div');
        this.resizeGuide.className = 'resize-guide';

        // 计算指示线的位置和高度
        const tableRect = table.getBoundingClientRect();
        const thRect = th.getBoundingClientRect();

        this.resizeGuide.style.height = `${tableRect.height}px`;
        this.resizeGuide.style.left = `${thRect.right - tableRect.left}px`;
        this.resizeGuide.style.top = '0';

        // 添加到表格容器
        const tableContainer = document.getElementById('dataTable');
        tableContainer.appendChild(this.resizeGuide);
    }

    createButtons(element,buttons,value,align) {
        // 清空现有内容
        element.innerHTML = '';
        //在element内，动态创建<div class="operation-area"  style="justify-content: left;">
        const container = document.createElement('div');
        container.className = 'operation-column';
        container.style.justifyContent = align || 'left';
        element.appendChild(container);
        // 根据配置添加按钮
        buttons.forEach(button => {
            const btn = document.createElement('button');
            btn.className = 'btn primary-btn';
            const icon = button.icon || '';
            btn.innerHTML = `${icon} ${button.text}`;
            btn.dataset.url = button.url;
            btn.dataset.method = button.method;
            btn.data = value;
            btn.addEventListener('click', (e) => {
                // 按照按钮配置执行对应的操作
                this.operaterButtonAction(button, btn);
            });

            container.appendChild(btn);
        });
        // 设置对齐方式
        element.style.justifyContent = align || 'left';
    }

    /**
     * 4.2 渲染表格数据
     */
    renderTableData() {
        const tbody = document.getElementById('tableBody');
        const columns = this.config.table.columns || [];

        // 清空表格数据
        tbody.innerHTML = '';

        // 如果没有数据
        if (this.tableData.length === 0) {
            const row = document.createElement('tr');
            const cell = document.createElement('td');
            cell.colSpan = columns.filter(col => col.visible !== false).length;
            cell.textContent = '暂无数据';
            cell.style.textAlign = 'center';
            row.appendChild(cell);
            tbody.appendChild(row);
            return;
        }

        // 渲染数据行
        this.tableData.forEach((rowData, rowIndex) => {
            const row = document.createElement('tr');

            // 渲染单元格
            columns.forEach(column => {
                if (column.checkbox) {
                    // 复选框列
                    const cell = document.createElement('td');
                    const checkboxContainer = document.createElement('div');
                    checkboxContainer.className = 'checkbox-container';

                    const checkbox = document.createElement('input');
                    checkbox.type = 'checkbox';
                    checkbox.className = 'row-checkbox';
                    checkbox.dataset.rowIndex = rowIndex;

                    checkbox.addEventListener('change', () => {
                        this.updateSelectedRows();
                    });

                    checkboxContainer.appendChild(checkbox);
                    cell.appendChild(checkboxContainer);
                    row.appendChild(cell);
                } else if (column.visible !== false) {
                    // 普通列，但只渲染可见的列
                    const cell = document.createElement('td');
                    cell.style.textAlign = column.align || 'left';
                    if(!column.type){
                        // 获取单元格值
                        let value = rowData[column.field];
                        // 如果有格式化函数
                        if (typeof column.formatter === 'function') {
                            value = column.formatter(value, rowData, rowIndex);
                        }
                        cell.innerHTML = value !== undefined ? value : '';
                    }else if(column.type==='button'){
                        this.createButtons(cell,column.buttons,rowData,column.align);
                    }
                    row.appendChild(cell);
                }

            });

            tbody.appendChild(row);
        });
    }

    /**
     * 4.3 加载表格数据
     */
    loadData() {
        // 显示加载中状态
        this.showLoading();

        // 获取请求配置
        const requestConfig = this.config.table.requst || {};
        const url = requestConfig.url;
        const method = requestConfig.method || 'GET';

        // 请求参数
        const params = {
            pageSize: this.pageSize,
            page: this.currentPage,
            searchCondition:this.searchParams
        };

        // 如果有排序
        if (this.sortField) {
            params.sort = this.sortField;
            params.order = this.sortOrder;
        }

        // 执行请求前的回调
        if (typeof requestConfig.before === 'function') {
            const beforeResult = requestConfig.before(params);
            if (beforeResult === false) return;
        }

        // 发送请求
        this.sendRequest(url, method, params).then(response => {
            // 更新表格数据
            this.tableData = response.data.list || [];
            this.totalRecords = response.data.total || 0;

            // 渲染表格数据
            this.renderTableData();

            // 更新分页信息
            this.updatePagination();

            // 请求成功回调
            if (typeof requestConfig.success === 'function') {
                requestConfig.success(response);
            }
        }).catch(error => {
            console.error('加载数据失败', error);

            // 显示错误信息
            this.showError(error.message || '加载数据失败');

            // 请求失败回调
            if (typeof requestConfig.error === 'function') {
                requestConfig.error(error);
            }
        }).finally(() => {
            // 隐藏加载中状态
            this.hideLoading();

            // 请求完成回调
            if (typeof requestConfig.complete === 'function') {
                requestConfig.complete();
            }
        });
    }

    /**
     * 4.3 显示加载中状态
     */
    showLoading() {
        const tableContainer = document.getElementById('dataTable');

        // 移除可能存在的旧加载指示器
        this.hideLoading();

        // 创建加载指示器
        const loadingIndicator = document.createElement('div');
        loadingIndicator.className = 'loading-indicator';

        // 创建加载文本容器
        const loadingText = document.createElement('div');
        loadingText.textContent = '数据加载中...';

        loadingIndicator.appendChild(loadingText);

        // 将相对定位应用于表格容器
        tableContainer.style.position = 'relative';
        tableContainer.style.minHeight = '200px'; // 确保有足够的空间显示加载指示器

        // 添加加载指示器
        tableContainer.appendChild(loadingIndicator);

        // 获取表头高度并调整加载指示器位置
        const thead = tableContainer.querySelector('thead');
        if (thead) {
            const theadHeight = thead.offsetHeight;
            loadingIndicator.style.top = theadHeight + 'px';
        }
    }

    /**
     * 设置按钮的加载状态
     * @param {HTMLElement|Object} button - 要设置加载状态的按钮元素或按钮配置对象
     * @param {boolean} isLoading - 是否显示加载状态
     */
    setButtonLoading(button, isLoading) {
        if (!button) return;
        // 保存按钮原始文本，以便在加载完成后恢复
        if (isLoading && !button.originalText) {
            button.originalText = button.innerHTML;
        }
        
        // 设置加载状态
        if (isLoading) {
            // 添加加载样式类
            if (button.classList && typeof button.classList.add === 'function') {
                button.classList.add('btn-loading');
            }
            
            // 创建加载指示器
            const loadingIcon = document.createElement('span');
            loadingIcon.className = 'btn-loading-icon';
            
            // 设置按钮内容为加载图标和"加载中..."文本
            button.innerHTML = '';
            button.appendChild(loadingIcon);
            button.appendChild(document.createTextNode(' 加载'));
            
            // 禁用按钮
            button.disabled = true;
        } else {
            // 移除加载样式类
            if (button.classList && typeof button.classList.remove === 'function') {
                button.classList.remove('btn-loading');
            }
            
            // 恢复按钮原始文本
            if (button.originalText) {
                button.innerHTML = button.originalText;
                delete button.originalText;
            }
            
            // 启用按钮
            button.disabled = false;
        }
    }

    /**
     * 4.4 隐藏加载中状态
     */
    hideLoading() {
        const loadingIndicator = document.querySelector('.loading-indicator');
        if (loadingIndicator) {
            loadingIndicator.remove();
        }
    }

    /**
     * 4.5 显示错误信息
     */
    showError(message) {
        const tbody = document.getElementById('tableBody');
        const columns = this.config.table.columns || [];

        // 清空表格数据
        tbody.innerHTML = '';

        // 创建错误信息行
        const row = document.createElement('tr');
        const cell = document.createElement('td');
        cell.colSpan = columns.filter(col => col.visible !== false).length;
        cell.textContent = message || '加载数据时出错';
        cell.style.textAlign = 'center';
        cell.style.color = 'red';
        row.appendChild(cell);
        tbody.appendChild(row);
    }

    /**
     * 4.5 处理排序
     */
    handleSort(field) {
        // 如果点击的是当前排序字段，切换排序顺序
        if (field === this.sortField) {
            this.sortOrder = this.sortOrder === 'asc' ? 'desc' : 'asc';
        } else {
            this.sortField = field;
            this.sortOrder = 'asc';
        }

        // 更新表头排序图标
        const headers = document.querySelectorAll('#dataTable th.sortable');
        headers.forEach(header => {
            const sortIcon = header.querySelector('.sort-icon');
            if (header.dataset.field === this.sortField) {
                sortIcon.innerHTML = this.sortOrder === 'asc' ? '↑' : '↓';
                header.classList.add('sorted');
            } else {
                sortIcon.innerHTML = '↕';
                header.classList.remove('sorted');
            }
        });

        // 重新加载数据
        this.loadData();
    }

    /**
     * 4.6 更新选中行
     */
    updateSelectedRows() {
        const checkboxes = document.querySelectorAll('#dataTable .row-checkbox:checked');
        this.selectedRows = [];

        checkboxes.forEach(checkbox => {
            const rowIndex = parseInt(checkbox.dataset.rowIndex);
            if (!isNaN(rowIndex) && this.tableData[rowIndex]) {
                this.selectedRows.push(this.tableData[rowIndex]);
            }
        });

        // 更新全选框状态
        const totalCheckboxes = document.querySelectorAll('#dataTable .row-checkbox').length;
        const selectAllCheckbox = document.querySelector('#dataTable .select-all-checkbox');

        if (checkboxes.length === 0) {
            selectAllCheckbox.checked = false;
            selectAllCheckbox.indeterminate = false;
        } else if (checkboxes.length === totalCheckboxes) {
            selectAllCheckbox.checked = true;
            selectAllCheckbox.indeterminate = false;
        } else {
            selectAllCheckbox.checked = false;
            selectAllCheckbox.indeterminate = true;
        }
    }

    /**
     * 4.7 获取选中行数据
     */
    getSelectedRows() {
        return this.selectedRows;
    }

    /**
     * 5. 初始化分页
     */
    initPagination() {
        // 动态创建页面大小选择器选项
        const pageSizeSelect = document.getElementById('pageSizeSelect');
        if (pageSizeSelect) {
            // 清空现有选项
            pageSizeSelect.innerHTML = '';

            // 获取配置中的页面大小选项
            const pageSizeOptions = this.config.pagination.pageSizeOptions || [10, 20, 50, 100];

            // 创建选项
            pageSizeOptions.forEach(size => {
                const option = document.createElement('option');
                option.value = size;
                option.textContent = size;
                pageSizeSelect.appendChild(option);
            });

            // 设置当前选中的页面大小
            const options = pageSizeSelect.querySelectorAll('option');
            options.forEach(option => {
                if (parseInt(option.value) === this.pageSize) {
                    option.selected = true;
                }
            });

            // 添加事件监听
            pageSizeSelect.addEventListener('change', (e) => {
                this.pageSize = parseInt(e.target.value);
                this.currentPage = 1; // 重置为第一页
                this.loadData();
            });
        }

        // 监听分页按钮点击事件
        const pagination = document.querySelector('.pagination');
        if (pagination) {
            pagination.addEventListener('click', (e) => {
                const pageLink = e.target.closest('.page-link');
                if (!pageLink) return;

                const pageItem = pageLink.parentNode;
                if (pageItem.classList.contains('disabled') || pageItem.classList.contains('active')) {
                    return;
                }

                if (pageItem.classList.contains('first')) {
                    this.currentPage = 1;
                } else if (pageItem.classList.contains('last')) {
                    this.currentPage = Math.ceil(this.totalRecords / this.pageSize) || 1;
                } else if (pageItem.classList.contains('prev')) {
                    this.currentPage = Math.max(1, this.currentPage - 1);
                } else if (pageItem.classList.contains('next')) {
                    const totalPages = Math.ceil(this.totalRecords / this.pageSize) || 1;
                    this.currentPage = Math.min(totalPages, this.currentPage + 1);
                } else {
                    // 数字页码
                    const pageNumber = parseInt(pageLink.textContent);
                    if (!isNaN(pageNumber)) {
                        this.currentPage = pageNumber;
                    }
                }

                this.loadData();
            });
        }

        // 监听跳转页码输入框
        const paginationJump = document.querySelector('.pagination-jump');
        if (paginationJump) {
            const jumpInput = paginationJump.querySelector('input');
            const jumpButton = paginationJump.querySelector('button');

            jumpButton.addEventListener('click', () => {
                const pageNumber = parseInt(jumpInput.value);
                if (!isNaN(pageNumber) && pageNumber > 0) {
                    const totalPages = Math.ceil(this.totalRecords / this.pageSize) || 1;
                    this.currentPage = Math.min(totalPages, Math.max(1, pageNumber));
                    this.loadData();
                }
            });

            // 回车键跳转
            jumpInput.addEventListener('keypress', (e) => {
                if (e.key === 'Enter') {
                    jumpButton.click();
                }
            });
        }
    }

    /**
     * 5.1 更新分页
     */
    updatePagination() {
        // 计算总页数
        const totalPages = Math.ceil(this.totalRecords / this.pageSize) || 1;

        // 更新分页信息
        const startRecord = this.totalRecords > 0 ? (this.currentPage - 1) * this.pageSize + 1 : 0;
        const endRecord = Math.min(this.currentPage * this.pageSize, this.totalRecords);

        document.getElementById('currentRangeStart').textContent = startRecord;
        document.getElementById('currentRangeEnd').textContent = endRecord;
        document.getElementById('totalRecords').textContent = this.totalRecords;

        // 更新页码按钮状态
        const firstPageBtn = document.getElementById('firstPage');
        const prevPageBtn = document.getElementById('prevPage');
        const nextPageBtn = document.getElementById('nextPage');
        const lastPageBtn = document.getElementById('lastPage');

        // 禁用/启用首页和上一页按钮
        if (this.currentPage <= 1 || this.totalRecords === 0) {
            firstPageBtn.classList.add('disabled');
            prevPageBtn.classList.add('disabled');
        } else {
            firstPageBtn.classList.remove('disabled');
            prevPageBtn.classList.remove('disabled');
        }

        // 禁用/启用下一页和末页按钮
        if (this.currentPage >= totalPages || this.totalRecords === 0) {
            nextPageBtn.classList.add('disabled');
            lastPageBtn.classList.add('disabled');
        } else {
            nextPageBtn.classList.remove('disabled');
            lastPageBtn.classList.remove('disabled');
        }

        // 更新页码数字
        const paginationNumbers = document.getElementById('paginationNumbers');
        paginationNumbers.innerHTML = '';

        // 如果没有数据，只显示一个禁用的"1"页
        if (this.totalRecords === 0) {
            const pageBtn = document.createElement('span');
            pageBtn.className = 'pagination-btn active';
            pageBtn.textContent = '1';
            paginationNumbers.appendChild(pageBtn);
            return;
        }

        // 计算显示的页码范围
        let startPage = Math.max(1, this.currentPage - 2);
        let endPage = Math.min(totalPages, startPage + 4);

        // 调整页码范围以确保始终显示5个数字页码（如果总页数足够）
        if (endPage - startPage < 4 && totalPages > 4) {
            startPage = Math.max(1, endPage - 4);
        }

        // 添加页码按钮
        for (let i = startPage; i <= endPage; i++) {
            const pageBtn = document.createElement('span');
            pageBtn.className = 'pagination-btn' + (i === this.currentPage ? ' active' : '');
            pageBtn.textContent = i;

            // 为非当前页添加点击事件
            if (i !== this.currentPage) {
                pageBtn.addEventListener('click', () => {
                    this.currentPage = i;
                    this.loadData();
                });
            }

            paginationNumbers.appendChild(pageBtn);
        }

        // 如果结束页小于总页数，添加省略号和最后一页
        if (endPage < totalPages) {
            // 添加省略号
            const ellipsis = document.createElement('span');
            ellipsis.className = 'pagination-ellipsis';
            ellipsis.textContent = '...';
            paginationNumbers.appendChild(ellipsis);

            // 添加最后一页
            const lastPageNumBtn = document.createElement('span');
            lastPageNumBtn.className = 'pagination-btn';
            lastPageNumBtn.textContent = totalPages;

            lastPageNumBtn.addEventListener('click', () => {
                this.currentPage = totalPages;
                this.loadData();
            });

            paginationNumbers.appendChild(lastPageNumBtn);
        }

        // 更新跳转页码输入框
        const jumpPageInput = document.getElementById('jumpPageInput');
        jumpPageInput.value = this.currentPage;
        jumpPageInput.max = totalPages;
        jumpPageInput.disabled = this.totalRecords === 0;

        // 更新跳转按钮
        const jumpPageBtn = document.getElementById('jumpPageBtn');
        jumpPageBtn.disabled = this.totalRecords === 0;

        // 初始化分页按钮事件（如果尚未初始化）
        if (!this.paginationEventsInitialized) {
            this.initPaginationEvents();
            this.paginationEventsInitialized = true;
        }
    }

    /**
     * 5.2 初始化分页按钮事件
     */
    initPaginationEvents() {
        // 首页按钮
        document.getElementById('firstPage').addEventListener('click', () => {
            if (this.currentPage > 1) {
                this.currentPage = 1;
                this.loadData();
            }
        });

        // 上一页按钮
        document.getElementById('prevPage').addEventListener('click', () => {
            if (this.currentPage > 1) {
                this.currentPage--;
                this.loadData();
            }
        });

        // 下一页按钮
        document.getElementById('nextPage').addEventListener('click', () => {
            const totalPages = Math.ceil(this.totalRecords / this.pageSize) || 1;
            if (this.currentPage < totalPages) {
                this.currentPage++;
                this.loadData();
            }
        });

        // 末页按钮
        document.getElementById('lastPage').addEventListener('click', () => {
            const totalPages = Math.ceil(this.totalRecords / this.pageSize) || 1;
            if (this.currentPage < totalPages) {
                this.currentPage = totalPages;
                this.loadData();
            }
        });

        // 跳转按钮
        document.getElementById('jumpPageBtn').addEventListener('click', () => {
            const totalPages = Math.ceil(this.totalRecords / this.pageSize) || 1;
            const pageNum = parseInt(document.getElementById('jumpPageInput').value);

            if (!isNaN(pageNum) && pageNum > 0 && pageNum <= totalPages) {
                this.currentPage = pageNum;
                this.loadData();
            } else {
                alert(`请输入1-${totalPages}之间的页码`);
                document.getElementById('jumpPageInput').value = this.currentPage;
            }
        });

        // 回车键跳转
        document.getElementById('jumpPageInput').addEventListener('keypress', (e) => {
            if (e.key === 'Enter') {
                document.getElementById('jumpPageBtn').click();
            }
        });
    }

    /**
     * 6. 初始化事件监听
     */
    initEventListeners() {
        // 搜索按钮点击事件
        document.getElementById('searchBtn').addEventListener('click', () => {
            this.search();
        });

        // 重置按钮点击事件
        document.getElementById('resetBtn').addEventListener('click', () => {
            this.resetSearch();
        });
    }

    /**
     * 7. 初始化分隔线拖拽功能
     */
    initSplitter() {
        const splitter = document.querySelector('.splitter');
        const tableArea = document.querySelector('.table-area');
        const searchArea = document.querySelector('.search-area');
        const toggleBtn = document.querySelector('.splitter-toggle');

        let isResizing = false;
        let startX = 0;
        let startWidth = 0;
        let isCollapsed = true; // 初始状态为收缩
        let lastWidth = 300; // 存储收缩前的宽度

        // 在DOM加载完成后启用平滑过渡效果
        setTimeout(() => {
            searchArea.style.transition = 'width 0.3s, opacity 0.3s, visibility 0.3s';
        }, 300);

        // 切换收缩/展开状态
        toggleBtn.addEventListener('click', (e) => {
            e.stopPropagation(); // 阻止事件冒泡，避免触发分隔线的拖动功能
            isCollapsed = !isCollapsed;

            if (isCollapsed) {
                // 收缩
                lastWidth = searchArea.offsetWidth || lastWidth; // 记住当前宽度
                searchArea.classList.add('collapsed');
                toggleBtn.innerHTML = '‹'; // 改变箭头方向
                toggleBtn.title = "展开查询面板";
            } else {
                // 展开
                searchArea.classList.remove('collapsed');
                searchArea.style.width = `${lastWidth}px`;
                toggleBtn.innerHTML = '›'; // 恢复箭头方向
                toggleBtn.title = "收缩查询面板";
            }
        });

        splitter.addEventListener('mousedown', (e) => {
            // 如果点击的是切换按钮，不启动拖动
            if (e.target.classList.contains('splitter-toggle')) return;

            isResizing = true;
            startX = e.clientX;
            startWidth = searchArea.offsetWidth;

            document.addEventListener('mousemove', onMouseMove);
            document.addEventListener('mouseup', onMouseUp);

            // 添加鼠标样式
            document.body.style.cursor = 'col-resize';
            document.body.style.userSelect = 'none';
        });

        function onMouseMove(e) {
            if (!isResizing) return;

            const deltaX = startX - e.clientX;
            const newWidth = Math.max(200, Math.min(500, startWidth + deltaX));

            // 如果在收缩状态下调整宽度，则自动展开
            if (isCollapsed) {
                isCollapsed = false;
                searchArea.classList.remove('collapsed');
                toggleBtn.innerHTML = '›';
                toggleBtn.title = "收缩查询面板";
            }

            searchArea.style.width = `${newWidth}px`;
            lastWidth = newWidth; // 更新存储的宽度
        }

        function onMouseUp() {
            isResizing = false;
            document.removeEventListener('mousemove', onMouseMove);
            document.removeEventListener('mouseup', onMouseUp);

            // 恢复鼠标样式
            document.body.style.cursor = '';
            document.body.style.userSelect = '';
        }

        // 响应式处理
        const handleResize = () => {
            if (window.innerWidth <= 768) {
                // 移动设备上调整方向
                toggleBtn.innerHTML = isCollapsed ? '˄' : '˅';
            } else {
                // 桌面设备上的方向
                toggleBtn.innerHTML = isCollapsed ? '‹' : '›';
            }
        };

        // 初始化和窗口大小变化时调用
        handleResize();
        window.addEventListener('resize', handleResize);
    }

    /**
     * 8. 执行搜索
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
     * 9. 重置搜索条件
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

    /**
     * 10. 发送AJAX请求
     */
    sendRequest(url, method, data) {
        return new Promise((resolve, reject) => {
            // 以下是真实AJAX请求的代码
            // 创建XMLHttpRequest对象
            const xhr = new XMLHttpRequest();

            // 配置请求
            xhr.open(method, url, true);

            // 设置请求头
            if (method.toUpperCase() !== 'GET') {
                xhr.setRequestHeader('Content-Type', 'application/json;charset=utf-8');
            }

            if (this.config.headers) {
                Object.entries(this.config.headers).forEach(([key, value]) => {
                    xhr.setRequestHeader(key, value);
                });
            }

            // 监听请求状态变化
            xhr.onreadystatechange = function() {
                if (xhr.readyState === 4) {
                    if (xhr.status >= 200 && xhr.status < 300) {
                        try {
                            const response = JSON.parse(xhr.responseText);
                            resolve(response);
                        } catch (error) {
                            reject(new Error('解析响应数据失败'));
                        }
                    } else {
                        reject(new Error(`请求失败，状态码：${xhr.status}`));
                    }
                }
            };

            // 监听请求错误
            xhr.onerror = function(e) {
                console.error('网络请求错误:', e);
                reject(new Error('网络错误，请检查您的网络连接或服务器状态'));
            };

            // 添加超时处理
            xhr.timeout = 30000; // 30秒超时
            xhr.ontimeout = function() {
                reject(new Error('请求超时，请稍后重试'));
            };

            // 发送请求
            try {
                if (method.toUpperCase() === 'GET') {
                    // 将数据转换为查询字符串
                    const queryParams = new URLSearchParams();
                    for (const key in data) {
                        if (data.hasOwnProperty(key)) {
                            queryParams.append(key, data[key]);
                        }
                    }

                    const queryString = queryParams.toString();
                    xhr.send(queryString ? null : null);
                } else {
                    // 发送 JSON 数据
                    xhr.send(JSON.stringify(data || {}));
                }
            } catch (error) {
                console.error('发送请求时出错:', error);
                reject(new Error('发送请求失败，请稍后重试'));
            }
        });
    }
}