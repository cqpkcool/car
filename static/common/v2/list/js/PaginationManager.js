/**
 * 5、分页管理器类
 * 继承自TableManager，实现分页相关功能
 */
class PaginationManager extends TableManager {
    constructor(config) {
        super(config);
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
                dialog.alert(`请输入1-${totalPages}之间的页码`);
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
} 