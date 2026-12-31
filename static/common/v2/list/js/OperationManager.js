/**
 * 2、操作管理器类
 * 继承自BaseManager，实现按钮操作相关功能
 */
class OperationManager extends BaseManager {
    constructor(config) {
        super(config);
    }

    /**
     * 初始化操作按钮
     */
    initOperationButtons() {
        const operationArea = document.getElementById('operationArea');
        if (!this.config||
            !this.config.operation||
            !this.config.operation.buttons||
            this.config.operation.buttons.length<0){
            if(operationArea){
                operationArea.remove();
            }
            return;
        }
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
                // 按照按钮配置执行对应的操作
                this.executeButtonAction(button, btn);
            });

            operationArea.appendChild(btn);
        });

        // 设置对齐方式
        operationArea.style.justifyContent = this.config.operation.align || 'left';
    }
    /**
     * 导入Excel文件
     * @param {Object} button 按钮配置
     * @param {HTMLElement} btn 按钮DOM元素
     */
    importToExcel(button, btn) {
        const fileInput = document.createElement('input');
        fileInput.type = 'file';
        fileInput.accept = '.xlsx, .xls';
        fileInput.style.display = 'none';
        document.body.appendChild(fileInput);
        fileInput.click();

        fileInput.addEventListener('change', (e) => {
            if (fileInput.files.length === 0) {
                document.body.removeChild(fileInput);
                return;
            }

            const formData = new FormData();
            formData.append('file', fileInput.files[0]);
            
            this.setButtonLoading(btn, true);
            
            const dialog = window.dialog || { 
                success: (msg) => dialog.alert(msg), 
                error: (msg) => dialog.alert(msg)
            };
            
            fetch(button.url, {
                method: button.method || 'POST',
                body: formData
            })
            .then(response => {
                if (!response.ok) throw new Error('导入失败');
                return response.json();
            })
            .then(() => {
                dialog.success('导入成功');
                this.loadData();
            })
            .catch(error => {
                dialog.error('导入失败：' + (error.message || '请检查文件格式是否正确'));
                console.error('导入错误:', error);
            })
            .finally(() => {
                this.setButtonLoading(btn, false);
                document.body.removeChild(fileInput);
            });
        });
    }

    /**
     * 导出Excel文件
     * @param {Object} button 按钮配置
     * @param {HTMLElement} btn 按钮DOM元素
     * @param {Object} data 导出数据
     */
    exportToExcel(button, btn, data) {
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
        .then(blob => this.downloadFile(blob, this.config.title + '.xlsx'))
        .catch(error => {
            const dialog = window.dialog || { error: (msg) => dialog.alert(msg) };
            dialog.error('导出失败，请稍后重试');
        })
        .finally(() => {
            this.setButtonLoading(btn, false);
        });
    }
} 