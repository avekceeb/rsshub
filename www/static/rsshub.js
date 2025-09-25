function ajaxGet(url) {
    const xhr = new XMLHttpRequest();
    xhr.open("GET", url, true);
    xhr.onload = (e) => {
        if (xhr.readyState === 4) {
            if (xhr.status === 200) {
                console.log(xhr.responseText);
            } else {
                console.error(xhr.statusText);
            }
        }
    };
    xhr.onerror = (e) => {
        console.error(xhr.statusText);
    };
    xhr.send(null);
}

function askBeforeRequest(url, msg) {
    msg = msg || "Are you sure?"
    if (confirm(msg)) {
        // ajaxGet(url);
        window.open(url,'_self');
    }
}