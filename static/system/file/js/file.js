// 当前路径
let currentPath = '';
let selectedMoveTarget = null;
let currentMovingFile = null;
let currentMovingDir = '';

// 上传任务列表
let uploadTasks = new Map();

// 当前预览的文件路径
let currentPreviewFile = '';

// 页面加载完成后执行
document.addEventListener('DOMContentLoaded', function() {
    // 确保上传面板默认隐藏
    const uploadOverlay = document.getElementById('uploadOverlay');
    if (uploadOverlay) {
        uploadOverlay.style.display = 'none';
    }
    
    loadFileList();
    initFileUpload();
    initSimpleUploadDragDrop();
    updateBreadcrumb();
    updateFileCount();
});

// 更新面包屑导航
function updateBreadcrumb() {
    const breadcrumb = document.getElementById('pathBreadcrumb');
    breadcrumb.innerHTML = '';

    // 添加根目录
    const rootSpan = document.createElement('span');
    rootSpan.textContent = '全部文件';
    rootSpan.onclick = () => navigateTo('');
    breadcrumb.appendChild(rootSpan);

    // 如果当前不在根目录,添加路径导航
    if (currentPath) {
        const paths = currentPath.split('/').filter(p => p);
        
        paths.forEach((path, index) => {
            const separator = document.createElement('span');
            separator.className = 'separator';
            separator.textContent = ' / ';
            breadcrumb.appendChild(separator);
            
            // 构建到当前节点的完整路径
            const fullPath = '/' + paths.slice(0, index + 1).join('/');
            
            const pathSpan = document.createElement('span');
            pathSpan.textContent = path;
            pathSpan.onclick = () => navigateTo(fullPath);
            breadcrumb.appendChild(pathSpan);
        });
    }
}

// 导航到指定目录
function navigateTo(path) {
    if (path === currentPath) {
        return;
    }else if (path === '') {
        currentPath = path;
    }else if (path.startsWith('/')) {
        currentPath = path;
    }else{
        currentPath = '/' + path;
    }
    
    loadFileList();
    updateBreadcrumb();
}

// 获取文件列表
function loadFileList() {
    fetch('/system/file/list?path=' + encodeURIComponent(currentPath))
        .then(response => response.json())
        .then(response => {
            if (response.code === 0) {
                renderFileList(response.data);
                updateFileCount(response.data.length);
            } else {
                showError(response.msg);
            }
        })
        .catch(() => showError('获取文件列表失败'));
}

// 渲染文件列表 - 更新为新的HTML结构
function renderFileList(files) {
    const fileList = document.getElementById('fileList');
    fileList.innerHTML = '';

    files.forEach(file => {
        const fileRow = document.createElement('div');
        fileRow.className = 'file-item-row file-item';
        fileRow.dataset.path = file.path;
        
        // 多选复选框列
        const selectDiv = document.createElement('div');
        selectDiv.className = 'file-item-select';
        const checkbox = document.createElement('input');
        checkbox.type = 'checkbox';
        checkbox.className = 'file-checkbox';
        checkbox.onchange = () => toggleFileSelection(checkbox, fileRow);
        selectDiv.appendChild(checkbox);
        
        // 文件名列
        const nameDiv = document.createElement('div');
        nameDiv.className = 'file-item-name';
        
        // 检查是否为网格视图
        const isGridView = document.querySelector('.file-list-container').classList.contains('grid-view');
        
        if (isGridView) {
            // 网格视图：添加缩略图容器
            const thumbnailContainer = document.createElement('div');
            thumbnailContainer.className = 'thumbnail-container';
            
            if (file.isDir) {
                // 文件夹图标
                const folderIcon = document.createElement('div');
                folderIcon.className = 'file-type-icon folder';
                folderIcon.textContent = '📁';
                thumbnailContainer.appendChild(folderIcon);
            } else {
                // 文件缩略图或图标
                createThumbnail(file, thumbnailContainer);
            }
            
            nameDiv.appendChild(thumbnailContainer);
        } else {
            // 列表视图：使用原来的图标
            const icon = document.createElement('span');
            icon.className = 'icon';
            icon.textContent = file.isDir ? '📁' : getFileIcon(file.name);
            nameDiv.appendChild(icon);
        }
        
        // 创建文件名元素
        const name = document.createElement('span');
        name.className = 'name file-name';
        name.textContent = file.name || '未知文件';
        name.title = file.name; // 添加提示文本
        console.log('设置文件名:', file.name, '到元素:', name); // 调试日志
        nameDiv.appendChild(name);
        
        // 确保文件名元素在列表视图中可见
        if (!isGridView) {
            name.style.display = 'inline-block';
            name.style.color = '#333';
            name.style.fontSize = '13px';
        }
        
        // 如果是文件夹，点击打开
        if (file.isDir) {
            nameDiv.style.cursor = 'pointer';
            nameDiv.onclick = () => navigateTo(currentPath + '/' + file.name);
        }
        
        // 大小列
        const sizeDiv = document.createElement('div');
        sizeDiv.className = 'file-item-size';
        sizeDiv.textContent = file.isDir ? '-' : formatSize(file.size);
        
        // 类型列
        const typeDiv = document.createElement('div');
        typeDiv.className = 'file-item-type';
        typeDiv.textContent = file.isDir ? '文件夹' : getFileType(file.name);
        
        // 悬停操作按钮
        const actionsDiv = document.createElement('div');
        actionsDiv.className = 'file-item-actions hover-actions';
        
        if (!file.isDir) {
            // 预览按钮
            const previewBtn = document.createElement('button');
            previewBtn.className = 'btn btn-action';
            previewBtn.textContent = '预览';
            previewBtn.onclick = (e) => {
                e.stopPropagation();
                previewFile(file.path);
            };
            actionsDiv.appendChild(previewBtn);
        }

        // 下载按钮
        const downloadBtn = document.createElement('button');
        downloadBtn.className = 'btn btn-action';
        downloadBtn.textContent = '下载';
        downloadBtn.onclick = (e) => {
            e.stopPropagation();
            downloadFile(file.path);
        };
        actionsDiv.appendChild(downloadBtn);
        
        // 移动按钮
        const moveBtn = document.createElement('button');
        moveBtn.className = 'btn btn-action';
        moveBtn.textContent = '移动';
        moveBtn.onclick = (e) => {
            e.stopPropagation();
            showMoveDialog(file.path);
        };
        actionsDiv.appendChild(moveBtn);
        
        // 删除按钮
        const deleteBtn = document.createElement('button');
        deleteBtn.className = 'btn btn-action btn-danger';
        deleteBtn.textContent = '删除';
        deleteBtn.onclick = (e) => {
            e.stopPropagation();
            file.isDir ? deleteDirectory(file.path) : deleteFile(file.path);
        };
        actionsDiv.appendChild(deleteBtn);

        fileRow.appendChild(selectDiv);
        fileRow.appendChild(nameDiv);
        fileRow.appendChild(sizeDiv);
        fileRow.appendChild(typeDiv);
        fileRow.appendChild(actionsDiv);
        fileList.appendChild(fileRow);
    });
}

// 获取文件图标
function getFileIcon(filename) {
    const ext = filename.split('.').pop().toLowerCase();
    const iconMap = {
        'pdf': '📄',
        'doc': '📄', 'docx': '📄',
        'xls': '📊', 'xlsx': '📊',
        'ppt': '📊', 'pptx': '📊',
        'txt': '📝',
        'jpg': '🖼️', 'jpeg': '🖼️', 'png': '🖼️', 'gif': '🖼️',
        'mp4': '🎬', 'avi': '🎬', 'mov': '🎬',
        'mp3': '🎵', 'wav': '🎵',
        'zip': '📦', 'rar': '📦', '7z': '📦',
        'exe': '⚙️',
        'html': '🌐', 'htm': '🌐',
        'css': '🎨',
        'js': '⚡'
    };
    return iconMap[ext] || '📄';
}

// 创建缩略图
function createThumbnail(file, container) {
    const ext = file.name.split('.').pop().toLowerCase();
    const imageExtensions = ['jpg', 'jpeg', 'png', 'gif', 'bmp', 'webp'];
    
    if (imageExtensions.includes(ext)) {
        // 图片文件：显示缩略图
        const loadingDiv = document.createElement('div');
        loadingDiv.className = 'thumbnail-loading';
        container.appendChild(loadingDiv);
        
        const img = document.createElement('img');
        img.className = 'thumbnail-image';
        img.style.display = 'none';
        
        img.onload = function() {
            container.removeChild(loadingDiv);
            img.style.display = 'block';
            container.appendChild(img);
        };
        
        img.onerror = function() {
            container.removeChild(loadingDiv);
            const placeholder = document.createElement('div');
            placeholder.className = 'file-type-icon image';
            placeholder.textContent = '🖼️';
            container.appendChild(placeholder);
        };
        
        // 使用缩略图接口作为图片源
        img.src = '/system/file/thumbnail?path=' + encodeURIComponent(file.path) + '&width=80&height=80';
    } else {
        // 非图片文件：显示文件类型图标
        const icon = document.createElement('div');
        icon.className = 'file-type-icon ' + getFileTypeClass(ext);
        icon.textContent = getFileIcon(file.name);
        container.appendChild(icon);
    }
}

// 获取文件类型类名
function getFileTypeClass(ext) {
    const typeMap = {
        'jpg': 'image', 'jpeg': 'image', 'png': 'image', 'gif': 'image', 'bmp': 'image', 'webp': 'image',
        'mp4': 'video', 'avi': 'video', 'mov': 'video', 'wmv': 'video', 'flv': 'video',
        'mp3': 'audio', 'wav': 'audio', 'flac': 'audio', 'aac': 'audio',
        'pdf': 'pdf',
        'doc': 'document', 'docx': 'document', 'xls': 'document', 'xlsx': 'document', 'ppt': 'document', 'pptx': 'document',
        'zip': 'archive', 'rar': 'archive', '7z': 'archive', 'tar': 'archive', 'gz': 'archive',
        'html': 'code', 'htm': 'code', 'css': 'code', 'js': 'code', 'json': 'code', 'xml': 'code'
    };
    return typeMap[ext] || 'document';
}

// 更新文件计数
function updateFileCount(count) {
    const fileCountElement = document.querySelector('.file-count');
    if (fileCountElement) {
        fileCountElement.textContent = `已全部加载，共${count || 0}个`;
    }
}

// 显示新建文件夹对话框
function showCreateDirDialog() {
    document.getElementById('dirName').value = '';
    const dialog = document.getElementById('createDirDialog');
    dialog.style.display = 'flex';
    dialog.classList.add('show');
    // 禁止页面滚动和调整大小
    document.body.classList.add('dialog-open');
}

// 创建目录
function createDirectory() {
    const dirName = document.getElementById('dirName').value.trim();
    if (!dirName) {
        showError('请输入文件夹名称');
        return;
    }

    const formData = new FormData();
    formData.append('path', currentPath);
    formData.append('name', dirName);

    fetch('/system/file/createDir', {
        method: 'POST',
        body: formData
    })
    .then(response => response.json())
    .then(response => {
        if (response.code === 0) {
            hideDialog('createDirDialog');
            loadFileList();
            // 创建目录通常不影响存储使用量，但为了保持一致性也刷新
            loadStorageInfo();
        } else {
            showError(response.msg);
        }
    })
    .catch(() => showError('创建失败'));
}

// 删除目录
function deleteDirectory(path) {
    pendingDeletePath = path;
    
    // 更新对话框内容为目录删除
    const fileNameElement = document.getElementById('deleteFileName');
    const confirmTitle = document.querySelector('.confirm-title');
    
    if (fileNameElement && confirmTitle) {
        const dirName = path.split('/').pop() || path;
        confirmTitle.textContent = '确定要删除这个文件夹吗？';
        fileNameElement.textContent = `文件夹：${dirName}（包含所有内容）`;
    }
    
    // 显示确认对话框
    const dialog = document.getElementById('confirmDeleteDialog');
    if (dialog) {
        dialog.style.display = 'flex';
        dialog.classList.add('show');
        document.body.classList.add('dialog-open');
        
        // 临时修改确认函数为删除目录
        const confirmBtn = dialog.querySelector('.btn-delete-confirm');
        if (confirmBtn) {
            confirmBtn.onclick = confirmDeleteDirectory;
        }
    }
}

// 确认删除目录
function confirmDeleteDirectory() {
    if (!pendingDeletePath) {
        return;
    }
    
    // 设置按钮为加载状态
    const confirmBtn = document.querySelector('.btn-delete-confirm');
    const originalText = confirmBtn.textContent;
    confirmBtn.textContent = '删除中...';
    confirmBtn.disabled = true;
    
    fetch('/system/file/deleteDir?path=' + encodeURIComponent(pendingDeletePath), {
        method: 'DELETE'
    })
    .then(response => response.json())
    .then(response => {
        if (response.code === 0) {
            showSuccess('文件夹删除成功');
            loadFileList();
            loadStorageInfo(); // 刷新存储信息
        } else {
            showError(response.msg);
        }
    })
    .catch(() => showError('删除失败'))
    .finally(() => {
        // 恢复按钮状态和功能
        const dialog = document.getElementById('confirmDeleteDialog');
        const confirmBtn = dialog?.querySelector('.btn-delete-confirm');
        if (confirmBtn) {
            confirmBtn.textContent = originalText;
            confirmBtn.disabled = false;
            confirmBtn.onclick = confirmDeleteFile;
        }
        
        // 恢复对话框标题
        const confirmTitle = document.querySelector('.confirm-title');
        if (confirmTitle) {
            confirmTitle.textContent = '确定要删除这个文件吗？';
        }
        
        hideDialog('confirmDeleteDialog');
        pendingDeletePath = null;
    });
}

// 显示移动文件对话框
function showMoveDialog(path) {
    currentMovingFile = path;
    selectedMoveTarget = null;
    // 获取当前文件所在的目录路径
    currentMovingDir = path.substring(0, path.lastIndexOf('/'));
    if (currentMovingDir === '') {
        currentMovingDir = '/';
    }
    loadDirectoryTree();
    const dialog = document.getElementById('moveFileDialog');
    dialog.style.display = 'flex';
    dialog.classList.add('show');
    // 禁止页面滚动和调整大小
    document.body.classList.add('dialog-open');
}

// 加载目录树
function loadDirectoryTree() {
    fetch('/system/file/dirTree')
        .then(response => response.json())
        .then(response => {
            if (response.code === 0) {
                renderDirectoryTree(response.data);
            } else {
                showError(response.msg);
            }
        })
        .catch(() => showError('加载目录树失败'));
}

// 渲染目录树
function renderDirectoryTree(directories) {
    const tree = document.getElementById('directoryTree');
    tree.innerHTML = '';

    function renderNode(node, level = 0) {
        // 如果是当前文件所在目录，则跳过
        if (node.path === currentMovingDir) {
            return null;
        }

        // 如果是正在移动的目录，则跳过该目录及其所有子目录
        if (currentMovingFile && node.path.startsWith(currentMovingFile + '/')) {
            return null;
        }

        const nodeDiv = document.createElement('div');
        nodeDiv.className = 'win10-tree-node';
        nodeDiv.dataset.path = node.path || '';
        
        // 添加缩进
        nodeDiv.style.paddingLeft = (level * 20) + 'px';
        
        // 添加展开/折叠图标
        const toggle = document.createElement('span');
        toggle.className = 'win10-tree-toggle';
        if (node.children && node.children.length > 0) {
            toggle.textContent = '▶';
            toggle.onclick = (e) => {
                e.stopPropagation();
                const children = nodeDiv.querySelector('.win10-tree-children');
                const isExpanded = toggle.textContent === '▼';
                toggle.textContent = isExpanded ? '▶' : '▼';
                children.style.display = isExpanded ? 'none' : 'block';
            };
        } else {
            toggle.textContent = ' ';
        }
        nodeDiv.appendChild(toggle);
        
        // 添加文件夹图标
        const icon = document.createElement('span');
        icon.className = 'win10-tree-icon';
        icon.textContent = '📁';
        nodeDiv.appendChild(icon);
        
        // 添加文件夹名称
        const label = document.createElement('span');
        label.className = 'win10-tree-label';
        label.textContent = node.name;
        nodeDiv.appendChild(label);
        
        // 点击选择目录
        nodeDiv.onclick = (e) => {
            e.stopPropagation();
            document.querySelectorAll('.win10-tree-node').forEach(n => n.classList.remove('selected'));
            nodeDiv.classList.add('selected');
            selectedMoveTarget = node.path;
        };
        
        // 添加子节点
        if (node.children && node.children.length > 0) {
            const childrenDiv = document.createElement('div');
            childrenDiv.className = 'win10-tree-children';
            childrenDiv.style.display = 'none';
            
            node.children.forEach(child => {
                const childNode = renderNode(child, level + 1);
                if (childNode) {
                    childrenDiv.appendChild(childNode);
                }
            });
            
            // 只有当子节点不为空时才添加子节点容器
            if (childrenDiv.children.length > 0) {
                nodeDiv.appendChild(childrenDiv);
            } else {
                // 如果没有可显示的子节点，则移除展开/折叠图标
                toggle.textContent = ' ';
            }
        }
        
        return nodeDiv;
    }

    // 添加根目录节点
    const rootNode = renderNode({
        name: '根目录',
        path: '',
        children: directories
    });
    
    if (rootNode) {
        // 默认展开根节点
        const rootToggle = rootNode.querySelector('.win10-tree-toggle');
        if (rootToggle.textContent !== ' ') {
            rootToggle.textContent = '▼';
            rootNode.querySelector('.win10-tree-children').style.display = 'block';
        }
        tree.appendChild(rootNode);
    }
}

// 移动文件
function moveFile() {
    if (!selectedMoveTarget) {
        showError('请选择目标文件夹');
        return;
    }

    // 如果目标路径是当前路径的子目录，不允许移动
    if (selectedMoveTarget.startsWith(currentMovingFile + '/')) {
        showError('不能移动到自己的子目录中');
        return;
    }

    const formData = new FormData();
    formData.append('oldPath', currentMovingFile);
    formData.append('newPath', selectedMoveTarget);

    fetch('/system/file/move', {
        method: 'POST',
        body: formData
    })
    .then(response => response.json())
    .then(response => {
        if (response.code === 0) {
            hideDialog('moveFileDialog');
            loadFileList();
            loadStorageInfo(); // 刷新存储信息
            loadSidebarTree(); // 重新加载目录树
        } else {
            showError(response.msg);
        }
    })
    .catch(() => showError('移动失败'));
}

// 隐藏对话框
function hideDialog(dialogId) {
    const dialog = document.getElementById(dialogId);
    dialog.style.display = 'none';
    dialog.classList.remove('show');
    // 恢复页面滚动和调整大小
    document.body.classList.remove('dialog-open');
    
    // 如果是删除确认对话框，清理相关状态
    if (dialogId === 'confirmDeleteDialog') {
        pendingDeletePath = null;
        pendingBatchDeletePaths = null;
        
        // 恢复确认按钮的功能为单文件删除
        const confirmBtn = dialog?.querySelector('.btn-delete-confirm');
        if (confirmBtn) {
            confirmBtn.onclick = confirmDeleteFile;
            confirmBtn.textContent = '确定删除';
            confirmBtn.disabled = false;
        }
        
        // 恢复对话框标题和文件名显示方式
        const confirmTitle = document.querySelector('.confirm-title');
        const fileNameElement = document.getElementById('deleteFileName');
        if (confirmTitle) {
            confirmTitle.textContent = '确定要删除这个文件吗？';
        }
        if (fileNameElement) {
            fileNameElement.innerHTML = '';
            fileNameElement.textContent = '此操作无法撤销';
        }
    }
}

// 初始化文件上传（保留功能但移除重复的拖拽代码）
function initFileUpload() {
    // 这个函数现在主要用于其他上传相关的初始化
    // 拖拽功能已移至 initSimpleUploadDragDrop 函数
    console.log('文件上传功能已初始化');
}

// 下载文件或目录
function downloadFile(path) {
    // 检查是否为目录，如果是目录则提示用户正在打包下载
    const pathSegments = path.split('/');
    const fileName = pathSegments[pathSegments.length - 1] || 'files';
    
    // 查找当前文件列表中的文件信息
    const fileList = document.querySelectorAll('.file-item-row');
    let isDirectory = false;
    
    for (const fileItem of fileList) {
        const itemPath = fileItem.dataset.path;
        if (itemPath === path) {
            // 检查是否有文件夹图标或类型为"文件夹"
            const typeCell = fileItem.querySelector('.file-item-type');
            if (typeCell && typeCell.textContent.trim() === '文件夹') {
                isDirectory = true;
            }
            break;
        }
    }
    
    if (isDirectory) {
        // 目录下载：显示打包提示
        showSuccess(`正在打包下载目录 "${fileName}"，请稍候...`);
        
        // 延迟一下让用户看到提示信息
        setTimeout(() => {
            window.location.href = '/system/file/download?path=' + encodeURIComponent(path);
        }, 500);
    } else {
        // 文件下载：直接下载
        window.location.href = '/system/file/download?path=' + encodeURIComponent(path);
    }
}

// 待删除的文件路径
let pendingDeletePath = null;
// 待批量删除的文件路径数组
let pendingBatchDeletePaths = null;

// 全选/取消全选
function toggleSelectAll() {
    const selectAllCheckbox = document.getElementById('selectAll');
    const fileItems = document.querySelectorAll('.file-list-body .file-item');
    
    fileItems.forEach(item => {
        const checkbox = item.querySelector('.file-checkbox');
        if (checkbox) {
            checkbox.checked = selectAllCheckbox.checked;
            if (selectAllCheckbox.checked) {
                item.classList.add('selected');
            } else {
                item.classList.remove('selected');
            }
        }
    });
    
    updateBatchDeleteButton();
}

// 更新批量删除按钮状态
function updateBatchDeleteButton() {
    const selectedItems = document.querySelectorAll('.file-list-body .file-item.selected');
    const batchDeleteBtn = document.querySelector('.batch-delete-btn');
    const selectedCount = document.getElementById('selectedCount');
    
    if (selectedItems.length > 0) {
        batchDeleteBtn.style.display = 'inline-flex';
        selectedCount.textContent = selectedItems.length;
    } else {
        batchDeleteBtn.style.display = 'none';
    }
    
    // 更新全选复选框状态
    const selectAllCheckbox = document.getElementById('selectAll');
    const allItems = document.querySelectorAll('.file-list-body .file-item');
    if (selectedItems.length === allItems.length && allItems.length > 0) {
        selectAllCheckbox.checked = true;
        selectAllCheckbox.indeterminate = false;
    } else if (selectedItems.length > 0) {
        selectAllCheckbox.checked = false;
        selectAllCheckbox.indeterminate = true;
    } else {
        selectAllCheckbox.checked = false;
        selectAllCheckbox.indeterminate = false;
    }
}

// 切换文件选择状态
function toggleFileSelection(checkbox, fileItem) {
    if (checkbox.checked) {
        fileItem.classList.add('selected');
    } else {
        fileItem.classList.remove('selected');
    }
    updateBatchDeleteButton();
}

// 批量删除
function batchDelete() {
    const selectedItems = document.querySelectorAll('.file-list-body .file-item.selected');
    const filePaths = Array.from(selectedItems).map(item => item.dataset.path);
    
    if (filePaths.length === 0) {
        showError('请选择要删除的文件');
        return;
    }
    
    // 保存待批量删除的文件路径
    pendingBatchDeletePaths = filePaths;
    
    // 获取文件名列表，用于显示
    const fileNames = filePaths.map(path => path.split('/').pop() || path);
    
    // 更新对话框内容为批量删除
    const fileNameElement = document.getElementById('deleteFileName');
    const confirmTitle = document.querySelector('.confirm-title');
    
    if (fileNameElement && confirmTitle) {
        confirmTitle.textContent = `确定要删除选中的 ${filePaths.length} 个文件吗？`;
        if (filePaths.length <= 5) {
            // 如果文件数量不多，显示具体文件名
            fileNameElement.innerHTML = `
                <div style="margin-bottom: 8px;">包含以下文件：</div>
                <div style="background: #f5f5f5; padding: 8px; border-radius: 4px; max-height: 120px; overflow-y: auto;">
                    ${fileNames.map(name => `<div style="margin: 2px 0;">• ${name}</div>`).join('')}
                </div>
            `;
        } else {
            // 如果文件数量较多，显示前几个文件名和省略号
            fileNameElement.innerHTML = `
                <div style="margin-bottom: 8px;">包含以下文件（显示前5个）：</div>
                <div style="background: #f5f5f5; padding: 8px; border-radius: 4px; max-height: 120px; overflow-y: auto;">
                    ${fileNames.slice(0, 5).map(name => `<div style="margin: 2px 0;">• ${name}</div>`).join('')}
                    <div style="margin: 6px 0; color: #666; font-style: italic;">...以及其他 ${filePaths.length - 5} 个文件</div>
                </div>
            `;
        }
    }
    
    // 显示确认对话框
    const dialog = document.getElementById('confirmDeleteDialog');
    if (dialog) {
        dialog.style.display = 'flex';
        dialog.classList.add('show');
        document.body.classList.add('dialog-open');
        
        // 临时修改确认函数为批量删除
        const confirmBtn = dialog.querySelector('.btn-delete-confirm');
        if (confirmBtn) {
            confirmBtn.onclick = confirmBatchDelete;
        }
    }
}

// 确认批量删除
function confirmBatchDelete() {
    if (!pendingBatchDeletePaths || pendingBatchDeletePaths.length === 0) {
        return;
    }
    
    // 设置按钮为加载状态
    const confirmBtn = document.querySelector('.btn-delete-confirm');
    const originalText = confirmBtn.textContent;
    confirmBtn.textContent = '删除中...';
    confirmBtn.disabled = true;
    
    // 调用批量删除
    deleteFiles(pendingBatchDeletePaths);
}

// 重置文件选择状态
function resetFileSelectionState() {
    // 取消所有文件项的选中状态
    const selectedItems = document.querySelectorAll('.file-list-body .file-item.selected');
    selectedItems.forEach(item => {
        item.classList.remove('selected');
        const checkbox = item.querySelector('.file-checkbox');
        if (checkbox) {
            checkbox.checked = false;
        }
    });
    
    // 重置全选复选框状态
    const selectAllCheckbox = document.getElementById('selectAll');
    if (selectAllCheckbox) {
        selectAllCheckbox.checked = false;
        selectAllCheckbox.indeterminate = false;
    }
    
    // 隐藏批量删除按钮
    const batchDeleteBtn = document.querySelector('.batch-delete-btn');
    if (batchDeleteBtn) {
        batchDeleteBtn.style.display = 'none';
    }
}

// 批量删除文件
function deleteFiles(filePaths) {
    fetch('/system/file/batch-delete', {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json',
        },
        body: JSON.stringify({
            paths: filePaths
        })
    })
    .then(response => response.json())
    .then(response => {
        if (response.code === 0) {
            showSuccess('批量删除成功');
            loadFileList(); // 重新加载文件列表
            loadStorageInfo(); // 刷新存储信息
            resetFileSelectionState(); // 重置选择状态
        } else {
            showError(response.msg || '批量删除失败');
        }
    })
    .catch(error => {
        console.error('批量删除失败:', error);
        showError('批量删除失败');
    })
    .finally(() => {
        // 如果是通过自定义对话框调用的批量删除，需要恢复按钮状态
        if (pendingBatchDeletePaths) {
            const dialog = document.getElementById('confirmDeleteDialog');
            const confirmBtn = dialog?.querySelector('.btn-delete-confirm');
            if (confirmBtn) {
                confirmBtn.textContent = '确定删除';
                confirmBtn.disabled = false;
                confirmBtn.onclick = confirmDeleteFile; // 恢复为单文件删除函数
            }
            
            // 恢复对话框标题
            const confirmTitle = document.querySelector('.confirm-title');
            if (confirmTitle) {
                confirmTitle.textContent = '确定要删除这个文件吗？';
            }
            
            // 关闭对话框并清理状态
            hideDialog('confirmDeleteDialog');
            pendingBatchDeletePaths = null;
        }
    });
}

// 显示删除确认对话框
function deleteFile(path) {
    pendingDeletePath = path;
    
    // 更新对话框中的文件名显示
    const fileName = path.split('/').pop() || path;
    const fileNameElement = document.getElementById('deleteFileName');
    if (fileNameElement) {
        // 确保单个文件删除时使用简单的文本显示
        fileNameElement.innerHTML = '';
        fileNameElement.textContent = `文件：${fileName}`;
    }
    
    // 显示确认对话框
    const dialog = document.getElementById('confirmDeleteDialog');
    if (dialog) {
        dialog.style.display = 'flex';
        dialog.classList.add('show');
        document.body.classList.add('dialog-open');
    }
}

// 确认删除文件
function confirmDeleteFile() {
    if (!pendingDeletePath) {
        return;
    }
    
    // 设置按钮为加载状态
    const confirmBtn = document.querySelector('.btn-delete-confirm');
    const originalText = confirmBtn.textContent;
    confirmBtn.textContent = '删除中...';
    confirmBtn.disabled = true;
    
    fetch('/system/file/delete?path=' + encodeURIComponent(pendingDeletePath), {
        method: 'DELETE'
    })
    .then(response => response.json())
    .then(response => {
        if (response.code === 0) {
            showSuccess('文件删除成功');
            loadFileList();
            loadStorageInfo(); // 刷新存储信息
        } else {
            showError(response.msg);
        }
    })
    .catch(() => showError('删除失败'))
    .finally(() => {
        // 恢复按钮状态
        confirmBtn.textContent = originalText;
        confirmBtn.disabled = false;
        
        // 关闭对话框并清理状态
        hideDialog('confirmDeleteDialog');
        pendingDeletePath = null;
    });
}

// 格式化文件大小
function formatSize(size) {
    const units = ['B', 'KB', 'MB', 'GB'];
    let i = 0;
    while (size >= 1024 && i < units.length - 1) {
        size /= 1024;
        i++;
    }
    return Math.round(size * 100) / 100 + ' ' + units[i];
}

// 获取文件类型
function getFileType(filename) {
    const ext = filename.split('.').pop().toLowerCase();
    const typeMap = {
        'txt': '文本文件',
        'pdf': 'PDF文档',
        'doc': 'Word文档',
        'docx': 'Word文档',
        'xls': 'Excel表格',
        'xlsx': 'Excel表格',
        'jpg': '图片',
        'jpeg': '图片',
        'png': '图片',
        'gif': '图片'
    };
    return typeMap[ext] || '未知类型';
}

// 显示成功消息
function showSuccess(message) {
    if (typeof showToast === 'function') {
        showToast('success', message);
    } 
}

// 显示错误消息
function showError(message) {
    if (typeof showToast === 'function') {
        showToast('error', message);
    } 
}

// 加载侧边栏目录树
function loadSidebarTree() {
    fetch('/system/file/dirTree')
        .then(response => response.json())
        .then(response => {
            if (response.code === 0) {
                renderSidebarTree(response.data);
            } else {
                showError(response.msg);
            }
        })
        .catch(() => showError('加载目录树失败'));
}

// 渲染侧边栏目录树
function renderSidebarTree(directories) {
    const tree = document.getElementById('sidebarTree');
    tree.innerHTML = '';

    // 添加根目录节点
    const rootNode = createTreeNode({
        name: '根目录',
        path: '',
        children: directories
    }, true);
    tree.appendChild(rootNode);
}

// 创建树节点
function createTreeNode(data, isRoot = false) {
    const node = document.createElement('div');
    node.className = 'tree-node';
    node.dataset.path = data.path;

    const content = document.createElement('div');
    content.className = 'tree-content';

    // 添加展开/折叠图标
    if (data.children && data.children.length > 0) {
        const toggle = document.createElement('span');
        toggle.className = 'tree-toggle';
        toggle.textContent = '▶';
        toggle.onclick = (e) => {
            e.stopPropagation();
            const children = node.querySelector('.tree-children');
            if (children.style.display === 'none') {
                children.style.display = 'block';
                toggle.textContent = '▼';
            } else {
                children.style.display = 'none';
                toggle.textContent = '▶';
            }
        };
        content.appendChild(toggle);
    } else {
        const spacer = document.createElement('span');
        spacer.style.width = '16px';
        spacer.style.display = 'inline-block';
        content.appendChild(spacer);
    }

    // 添加文件夹图标
    const icon = document.createElement('span');
    icon.className = 'tree-icon';
    icon.textContent = '📁';
    content.appendChild(icon);

    // 添加文件夹名称
    const name = document.createElement('span');
    name.textContent = data.name;
    content.appendChild(name);

    node.appendChild(content);

    // 点击事件
    content.onclick = () => {
        document.querySelectorAll('.tree-node').forEach(n => n.classList.remove('selected'));
        node.classList.add('selected');
        navigateTo(data.path);
    };

    // 添加子节点
    if (data.children && data.children.length > 0) {
        const childrenContainer = document.createElement('div');
        childrenContainer.className = 'tree-children';
        childrenContainer.style.display = isRoot ? 'block' : 'none';

        data.children.forEach(child => {
            const childNode = createTreeNode(child);
            childrenContainer.appendChild(childNode);
        });

        node.appendChild(childrenContainer);
    }

    return node;
}

// 初始化简洁上传按钮拖拽功能
function initSimpleUploadDragDrop() {
    const uploadBtn = document.querySelector('.btn-simple-upload');
    const fileListContainer = document.querySelector('.file-list-container');
    
    // 为上传按钮添加拖拽事件
    if (uploadBtn) {
        uploadBtn.addEventListener('dragover', (e) => {
            e.preventDefault();
            uploadBtn.classList.add('drag-over');
        });

        uploadBtn.addEventListener('dragleave', (e) => {
            e.preventDefault();
            uploadBtn.classList.remove('drag-over');
        });

        uploadBtn.addEventListener('drop', (e) => {
            e.preventDefault();
            uploadBtn.classList.remove('drag-over');
            const files = e.dataTransfer.files;
            handleFiles(files);
        });
    }
    
    // 为文件列表区域添加拖拽事件
    if (fileListContainer) {
        fileListContainer.addEventListener('dragover', (e) => {
            e.preventDefault();
            fileListContainer.classList.add('drag-over');
        });

        fileListContainer.addEventListener('dragleave', (e) => {
            e.preventDefault();
            fileListContainer.classList.remove('drag-over');
        });

        fileListContainer.addEventListener('drop', (e) => {
            e.preventDefault();
            fileListContainer.classList.remove('drag-over');
            const files = e.dataTransfer.files;
            handleFiles(files);
        });
    }
}

// 初始化上传面板中的添加文件按钮拖拽功能
function initAddMoreFilesDragDrop() {
    const addFilesBtn = document.querySelector('.btn-upload-control[onclick="addMoreFiles()"]');
    
    if (addFilesBtn) {
        addFilesBtn.addEventListener('dragover', (e) => {
            e.preventDefault();
            addFilesBtn.classList.add('drag-over');
        });

        addFilesBtn.addEventListener('dragleave', (e) => {
            e.preventDefault();
            addFilesBtn.classList.remove('drag-over');
        });

        addFilesBtn.addEventListener('drop', (e) => {
            e.preventDefault();
            addFilesBtn.classList.remove('drag-over');
            const files = e.dataTransfer.files;
            if (files.length > 0) {
                handleFiles(files);
            }
        });
    }
}

function handleFiles(files) {
    // 首先显示上传区域（如果还没有显示的话）
    const uploadOverlay = document.getElementById('uploadOverlay');
    if (uploadOverlay && uploadOverlay.style.display === 'none') {
        uploadOverlay.style.display = 'block';
        // 初始化添加文件按钮的拖拽功能
        setTimeout(() => {
            if (typeof initAddMoreFilesDragDrop === 'function') {
                initAddMoreFilesDragDrop();
            }
        }, 100);
    }
    
    const uploadList = document.getElementById('uploadList');
    if (!uploadList) {
        console.warn('Upload list element not found');
        return;
    }
    
    // 处理上传的文件，过滤掉已经在上传列表中的文件
    Array.from(files).forEach(file => {
        // 检查是否已经存在同名文件正在上传
        const existingTask = uploadTasks.get(file.name);
        if (existingTask) {
            console.log(`文件 ${file.name} 已在上传队列中`);
            return;
        }
        
        const uploadItem = createUploadItem(file);
        uploadList.appendChild(uploadItem);
        uploadFile(file, uploadItem);
    });
}

function createUploadItem(file) {
    const div = document.createElement('div');
    div.className = 'upload-item';
    div.innerHTML = `
        <div class="upload-info">
            <span class="filename">${file.name}</span>
            <span class="filesize">${formatSize(file.size)}</span>
        </div>
        <div class="progress">
            <div class="progress-bar" style="width: 0%"></div>
        </div>
        <div class="upload-status">
            <span class="status">准备上传...</span>
            <div class="upload-actions">
                <button class="btn-pause">暂停</button>
                <button class="btn-delete">删除</button>
            </div>
        </div>
    `;

    // 添加暂停/继续按钮事件
    const pauseBtn = div.querySelector('.btn-pause');
    pauseBtn.onclick = () => {
        const task = uploadTasks.get(file.name);
        if (task) {
            if (task.paused) {
                // 继续上传
                task.paused = false;
                pauseBtn.textContent = '暂停';
                task.uploadChunk();
            } else {
                // 暂停上传
                task.paused = true;
                pauseBtn.textContent = '继续';
                if (task.xhr) {
                    task.xhr.abort();
                }
            }
        }
    };

    // 添加删除按钮事件
    const deleteBtn = div.querySelector('.btn-delete');
    deleteBtn.onclick = () => {
        const task = uploadTasks.get(file.name);
        if (task && task.xhr) {
            task.xhr.abort();
        }
        uploadTasks.delete(file.name);
        div.remove();
        
        // 如果上传列表为空，提示用户可以关闭面板
        const uploadList = document.getElementById('uploadList');
        if (uploadList && uploadList.children.length === 0) {
            // 可以在这里添加提示或自动隐藏逻辑
        }
    };

    return div;
}

// 清空上传列表
function clearUploadList() {
    // 取消所有正在进行的上传
    uploadTasks.forEach(task => {
        if (task.xhr) {
            task.xhr.abort();
        }
    });
    
    // 清空任务列表
    uploadTasks.clear();
    
    // 清空上传列表DOM
    const uploadList = document.getElementById('uploadList');
    if (uploadList) {
        uploadList.innerHTML = '';
    }
    
    // 隐藏上传面板
    const uploadOverlay = document.getElementById('uploadOverlay');
    if (uploadOverlay) {
        uploadOverlay.style.display = 'none';
    }
}

function uploadFile(file, uploadItem) {
    const progressBar = uploadItem.querySelector('.progress-bar');
    const status = uploadItem.querySelector('.status');
    
    // 分片大小设置为1MB
    const chunkSize = 1024 * 1024;
    let start = 0;
    
    // 创建上传任务对象
    const task = {
        file,
        start,
        paused: false,
        xhr: null,
        uploadChunk: null,
        lastTime: Date.now(),
        lastLoaded: 0,
        speedHistory: [], // 速度历史记录，用于平滑计算
        lastUpdateTime: Date.now(), // 上次更新显示的时间
        updateInterval: 500 // 更新显示间隔（毫秒）
    };
    
    // 计算平滑的上传速度
    function calculateSmoothSpeed(loaded) {
        const now = Date.now();
        const timeElapsed = (now - task.lastTime) / 1000; // 转换为秒
        
        // 避免时间间隔过小导致速度计算不准确
        if (timeElapsed < 0.1) {
            return task.speedHistory.length > 0 ? 
                task.speedHistory[task.speedHistory.length - 1] : 0;
        }
        
        const bytesUploaded = loaded - task.lastLoaded;
        const currentSpeed = bytesUploaded / timeElapsed; // 字节/秒
        
        // 将当前速度添加到历史记录
        task.speedHistory.push(currentSpeed);
        
        // 只保留最近10次的速度记录，用于平滑计算
        if (task.speedHistory.length > 10) {
            task.speedHistory.shift();
        }
        
        // 计算平均速度（去掉最高值和最低值，避免异常值影响）
        let speeds = [...task.speedHistory];
        if (speeds.length >= 3) {
            speeds.sort((a, b) => a - b);
            speeds = speeds.slice(1, -1); // 去掉最高值和最低值
        }
        
        const avgSpeed = speeds.reduce((sum, speed) => sum + speed, 0) / speeds.length;
        
        task.lastTime = now;
        task.lastLoaded = loaded;
        
        return avgSpeed;
    }
    
    // 格式化速度显示
    function formatSpeed(bytesPerSecond) {
        // 处理异常值
        if (!bytesPerSecond || bytesPerSecond < 0) {
            return '0 B/s';
        }
        
        if (bytesPerSecond < 1024) {
            return Math.round(bytesPerSecond) + ' B/s';
        } else if (bytesPerSecond < 1024 * 1024) {
            // KB/s 保留1位小数，并对小数进行合理舍入
            const kbps = bytesPerSecond / 1024;
            return Math.round(kbps * 10) / 10 + ' KB/s';
        } else {
            // MB/s 保留1位小数，并对小数进行合理舍入
            const mbps = bytesPerSecond / 1024 / 1024;
            return Math.round(mbps * 10) / 10 + ' MB/s';
        }
    }
    
    // 发送分片
    task.uploadChunk = function uploadChunk() {
        if (task.paused) {
            return;
        }

        const end = Math.min(start + chunkSize, file.size);
        const chunk = file.slice(start, end);
        
        // 重置FormData
        const formData = new FormData();
        formData.append('file', chunk, file.name);
        formData.append('path', currentPath);
        
        const xhr = new XMLHttpRequest();
        task.xhr = xhr;
        
        xhr.open('POST', '/system/file/uploads', true);
        // 设置Content-Range头
        xhr.setRequestHeader('Content-Range', `bytes ${start}-${end-1}/${file.size}`);
        
        xhr.upload.onprogress = function(e) {
            if (e.lengthComputable) {
                const totalProgress = ((start + e.loaded) / file.size) * 100;
                // 确保进度值在合理范围内
                const clampedProgress = Math.min(Math.max(totalProgress, 0), 100);
                progressBar.style.width = clampedProgress + '%';
                
                const now = Date.now();
                // 限制显示更新频率，避免过于频繁的更新
                if (now - task.lastUpdateTime >= task.updateInterval) {
                    // 计算平滑的上传速度
                    const smoothSpeed = calculateSmoothSpeed(start + e.loaded);
                    const speedText = formatSpeed(smoothSpeed);
                    const progress = Math.round(clampedProgress);
                    
                    // 确保进度显示不会倒退
                    const currentProgress = parseInt(status.textContent.match(/(\d+)%/)?.[1] || '0');
                    const displayProgress = Math.max(progress, currentProgress);
                    
                    status.textContent = `上传中 ${displayProgress}% (${speedText})`;
                    task.lastUpdateTime = now;
                }
            }
        };
        
        xhr.onload = function() {
            const response = JSON.parse(xhr.responseText);
            if (xhr.status === 200) {
                if (response.code === 0) {
                    if (end < file.size) {
                        // 继续上传下一个分片
                        start = end;
                        task.start = start;
                        task.uploadChunk();
                    } else {
                        // 上传完成
                        status.textContent = '上传完成';
                        uploadItem.classList.add('success');
                        // 从任务列表中移除
                        uploadTasks.delete(file.name);
                        // 刷新文件列表和存储信息
                        loadFileList();
                        loadStorageInfo();
                        
                        // 如果没有更多的上传任务，可以考虑自动隐藏上传面板
                        // 但为了用户体验，这里暂不自动隐藏，让用户手动关闭
                    }
                } else {
                    status.textContent = '上传失败：' + response.msg;
                    uploadItem.classList.add('error');
                    // 如果是存储空间不足错误，显示友好提示
                    if (response.msg && response.msg.includes('存储空间不足')) {
                        showError(response.msg);
                    }
                }
            } else {
                if (!task.paused) {
                    status.textContent = response.msg;
                    uploadItem.classList.add('error');
                    // 如果是存储空间不足错误，显示友好提示
                    if (response.msg && response.msg.includes('存储空间不足')) {
                        showError(response.msg);
                    }
                }
            }
        };
        
        xhr.onerror = function() {
            if (!task.paused) {
                status.textContent = '上传失败：网络错误';
                uploadItem.classList.add('error');
            }
        };
        
        xhr.send(formData);
    };
    
    // 将任务添加到任务列表
    uploadTasks.set(file.name, task);
    
    // 开始上传第一个分片
    task.uploadChunk();
}

// 添加清空按钮到上传列表
function initUploadListControls() {
    const uploadList = document.getElementById('uploadList');
    
    if (!uploadList) {
        console.warn('Upload list element not found');
        return;
    }
    
    // 检查是否已经存在控制按钮
    const existingControls = uploadList.parentNode.querySelector('.upload-controls');
    if (existingControls) {
        return;
    }
    
    const controls = document.createElement('div');
    controls.className = 'upload-controls';
    controls.innerHTML = `
        <button class="btn-clear-all">清空列表</button>
    `;
    
    // 添加清空按钮事件
    const clearBtn = controls.querySelector('.btn-clear-all');
    if (clearBtn) {
        clearBtn.onclick = clearUploadList;
    }
    
    // 将控制按钮添加到上传列表前面
    uploadList.parentNode.insertBefore(controls, uploadList);
}

// 预览文件
function previewFile(path) {
    currentPreviewFile = path;
    
    // 隐藏所有预览项
    document.querySelectorAll('.preview-item').forEach(item => {
        item.classList.remove('active');
    });
    
    // 根据文件类型显示相应的预览
    const ext = path.split('.').pop().toLowerCase();
    
    if (['jpg', 'jpeg', 'png', 'gif', 'bmp', 'webp'].includes(ext)) {
        // 图片预览
        const img = document.querySelector('#imagePreview img');
        img.src = '/system/file/preview?path=' + encodeURIComponent(path);
        document.getElementById('imagePreview').classList.add('active');
    } else if (['mp4', 'avi', 'mov', 'wmv', 'flv', 'webm'].includes(ext)) {
        // 视频预览
        const video = document.querySelector('#videoPreview video source');
        video.src = '/system/file/preview?path=' + encodeURIComponent(path);
        document.querySelector('#videoPreview video').load();
        document.getElementById('videoPreview').classList.add('active');
    } else if (ext === 'pdf') {
        // PDF预览
        const iframe = document.querySelector('#pdfPreview iframe');
        iframe.src = '/system/file/preview?path=' + encodeURIComponent(path);
        document.getElementById('pdfPreview').classList.add('active');
    } else if (['txt', 'log', 'md', 'js', 'css', 'html', 'xml', 'json'].includes(ext)) {
        // 文本预览
        fetch('/system/file/preview?path=' + encodeURIComponent(path))
            .then(response => response.text())
            .then(text => {
                document.querySelector('#textPreview pre').textContent = text;
                document.getElementById('textPreview').classList.add('active');
            })
            .catch(() => {
                document.getElementById('unsupportedPreview').classList.add('active');
            });
    } else if (['mp3', 'wav', 'ogg', 'aac', 'flac'].includes(ext)) {
        // 音频预览
        const audio = document.querySelector('#audioPreview audio source');
        audio.src = '/system/file/preview?path=' + encodeURIComponent(path);
        document.querySelector('#audioPreview audio').load();
        document.getElementById('audioPreview').classList.add('active');
    } else {
        // 不支持预览
        document.getElementById('unsupportedPreview').classList.add('active');
    }
    
    // 显示预览对话框
    const dialog = document.getElementById('previewDialog');
    dialog.style.display = 'flex';
    dialog.classList.add('show');
    // 禁止页面滚动和调整大小
    document.body.classList.add('dialog-open');
} 

// 键盘事件监听已合并到下方的右键菜单部分

// 点击对话框背景关闭对话框
document.addEventListener('click', function(e) {
    if (e.target.classList.contains('win10-dialog') && e.target.classList.contains('show')) {
        hideDialog(e.target.id);
    }
}); 

// 右键菜单相关变量
let currentContextMenu = null;
let currentContextFile = null;

// 显示右键菜单
function showContextMenu(event, file) {
    // 隐藏已存在的菜单
    hideContextMenu();
    
    currentContextFile = file;
    
    // 创建菜单容器
    const menu = document.createElement('div');
    menu.className = 'context-menu';
    menu.id = 'contextMenu';
    
    // 创建菜单项
    const menuItems = [];
    
    // 如果不是文件夹，添加预览选项
    if (!file.isDir) {
        menuItems.push({
            icon: '👁️',
            text: '预览',
            action: () => {
                previewFile(file.path);
                hideContextMenu();
            }
        });
    }
    
    // 下载选项
    menuItems.push({
        icon: '⬇️',
        text: '下载',
        action: () => {
            downloadFile(file.path);
            hideContextMenu();
        }
    });
    
    // 移动选项
    menuItems.push({
        icon: '📁',
        text: '移动',
        action: () => {
            showMoveDialog(file.path);
            hideContextMenu();
        }
    });
    
    // 分割线
    menuItems.push({ separator: true });
    
    // 删除选项
    menuItems.push({
        icon: '🗑️',
        text: '删除',
        action: () => {
            file.isDir ? deleteDirectory(file.path) : deleteFile(file.path);
            hideContextMenu();
        },
        danger: true
    });
    
    // 创建菜单项DOM
    menuItems.forEach(item => {
        if (item.separator) {
            const separator = document.createElement('div');
            separator.className = 'context-menu-separator';
            menu.appendChild(separator);
        } else {
            const menuItem = document.createElement('div');
            menuItem.className = 'context-menu-item';
            if (item.danger) {
                menuItem.classList.add('danger');
            }
            
            menuItem.innerHTML = `
                <span class="context-menu-icon">${item.icon}</span>
                <span class="context-menu-text">${item.text}</span>
            `;
            
            menuItem.addEventListener('click', (e) => {
                e.stopPropagation();
                item.action();
            });
            
            menu.appendChild(menuItem);
        }
    });
    
    // 添加到页面
    document.body.appendChild(menu);
    currentContextMenu = menu;
    
    // 计算菜单位置
    const menuRect = menu.getBoundingClientRect();
    const viewportWidth = window.innerWidth;
    const viewportHeight = window.innerHeight;
    
    let left = event.clientX;
    let top = event.clientY;
    
    // 防止菜单超出视口
    if (left + menuRect.width > viewportWidth) {
        left = viewportWidth - menuRect.width - 10;
    }
    if (top + menuRect.height > viewportHeight) {
        top = viewportHeight - menuRect.height - 10;
    }
    
    // 设置菜单位置
    menu.style.left = left + 'px';
    menu.style.top = top + 'px';
    
    // 显示菜单
    menu.classList.add('show');
    
    // 阻止默认右键菜单
    event.preventDefault();
    event.stopPropagation();
}

// 隐藏右键菜单
function hideContextMenu() {
    if (currentContextMenu) {
        currentContextMenu.remove();
        currentContextMenu = null;
        currentContextFile = null;
    }
}

// 点击其他地方隐藏菜单
document.addEventListener('click', function(e) {
    if (!e.target.closest('.context-menu')) {
        hideContextMenu();
    }
});

// 修改原有的键盘事件监听器，合并ESC键功能
document.addEventListener('keydown', function(e) {
    if (e.key === 'Escape') {
        // 先尝试隐藏右键菜单
        if (currentContextMenu) {
            hideContextMenu();
            return;
        }
        
        // 然后处理对话框
        const visibleDialog = document.querySelector('.win10-dialog.show');
        if (visibleDialog) {
            hideDialog(visibleDialog.id);
        }
    }
});