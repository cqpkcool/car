// 加载脚本的函数
function includeScript(url, callback) {
    const script = document.createElement('script');
    script.src = url;
    script.onload = callback;
    document.head.appendChild(script);
}

// 按顺序加载所有管理器文件，并在最后执行回调函数
function loadManagers(finalCallback) {
    includeScript('/static/common/v2/list/js/DialogManager.js', function() {
        includeScript('/static/common/v2/list/js/BaseManager.js', function() {
            includeScript('/static/common/v2/list/js/OperationManager.js', function() {
                includeScript('/static/common/v2/list/js/SearchManager.js', function() {
                    includeScript('/static/common/v2/list/js/TableManager.js', function() {
                        includeScript('/static/common/v2/list/js/PaginationManager.js', function() {
                            includeScript('/static/common/v2/list/js/EventManager.js', function() {
                                includeScript('/static/common/v2/list/js/SplitterManager.js', function() {
                                    includeScript('/static/common/v2/list/js/DataManager.js', function() {
                                        // 所有脚本加载完成后执行最终回调
                                        if (typeof finalCallback === 'function') {
                                            finalCallback();
                                        }
                                    });
                                });
                            });
                        });
                    });
                });
            });
        });
    });
}