let videoId = null;

async function refreshAccessToken() {
    const refreshToken = localStorage.getItem('refresh_token');
    if (!refreshToken) throw new Error('No refresh token');
    const response = await fetch('/api/auth/refresh', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ refresh_token: refreshToken }),
    });
    if (!response.ok) throw new Error('Refresh failed');
    const data = await response.json();
    localStorage.setItem('access_token', data.access_token);
    localStorage.setItem('refresh_token', data.refresh_token);
    return data.access_token;
}

async function authorizedFetch(url, options = {}) {
    let token = localStorage.getItem('access_token');
    if (!token) throw new Error('Unauthorized');
    const headers = {
        ...options.headers,
        'Authorization': `Bearer ${token}`,
    };
    if (!options.headers || !options.headers['Content-Type']) {
        headers['Content-Type'] = 'application/json';
    }
    const makeRequest = (t) => fetch(url, {
        ...options,
        headers: {
            ...headers,
            'Authorization': `Bearer ${t}`,
        },
    });
    let response = await makeRequest(token);
    if (response.status !== 401) return response;
    try {
        const newToken = await refreshAccessToken();
        token = newToken;
        response = await makeRequest(token);
    } catch (err) {
        localStorage.removeItem('access_token');
        localStorage.removeItem('refresh_token');
        window.location.href = '/';
        throw new Error('Session expired, please login again');
    }
    return response;
}

function getVideoIdFromURL() {
    const path = window.location.pathname;
    return path.split('/').pop();
}

async function loadStats() {
    try {
        const resp = await fetch(`/api/videos/${videoId}/stats`);
        if (resp.ok) {
            const stats = await resp.json();
            document.getElementById('likeCount').innerText = stats.likes;
            document.getElementById('dislikeCount').innerText = stats.dislikes;
            document.getElementById('shareCount').innerText = stats.shares;
            document.getElementById('viewCount').innerText = stats.views;
        }
    } catch (err) {
        console.error('Failed to load stats', err);
    }
}

async function recordView() {
    try {
        await fetch(`/api/videos/${videoId}/view`, { method: 'POST' });
    } catch (err) {}
}

async function sendLike(type) {
    const token = localStorage.getItem('access_token');
    if (!token) {
        alert('Войдите, чтобы ставить лайки');
        return;
    }
    try {
        const resp = await authorizedFetch(`/api/videos/${videoId}/like`, {
            method: 'POST',
            body: JSON.stringify({ type: type })
        });
        if (resp.ok) await loadStats();
    } catch (err) {
        console.error(err);
        alert('Ошибка: ' + err.message);
    }
}

async function shareVideo() {
    const token = localStorage.getItem('access_token');
    if (!token) {
        alert('Войдите, чтобы поделиться');
        return;
    }
    try {
        await authorizedFetch(`/api/videos/${videoId}/share`, { method: 'POST' });
        const shareCountSpan = document.getElementById('shareCount');
        let cnt = parseInt(shareCountSpan.innerText);
        shareCountSpan.innerText = cnt + 1;
        const url = window.location.href;
        await navigator.clipboard.writeText(url);
        alert('Ссылка скопирована!');
    } catch (err) {
        console.error(err);
        alert('Не удалось поделиться');
    }
}

async function loadComments(page = 1) {
    try {
        const resp = await fetch(`/api/videos/${videoId}/comments?page=${page}&pageSize=20`);
        if (resp.ok) {
            const data = await resp.json();
            renderComments(data.comments);
        }
    } catch (err) {
        console.error(err);
    }
}

function renderComments(comments) {
    const container = document.getElementById('commentsList');
    if (!comments.length) {
        container.innerHTML = '<p>✨ Пока ни одного комментария. Напишите что-нибудь!</p>';
        return;
    }
    let html = '';
    comments.forEach(c => {
        const date = new Date(c.created_at).toLocaleString();
        html += `
            <div class="comment">
                <div class="comment-email">${escapeHtml(c.user_email)}</div>
                <div>${escapeHtml(c.content)}</div>
                <div class="comment-date">${date}</div>
            </div>
        `;
    });
    container.innerHTML = html;
}

function escapeHtml(str) {
    return str.replace(/[&<>]/g, function(m) {
        if (m === '&') return '&amp;';
        if (m === '<') return '&lt;';
        if (m === '>') return '&gt;';
        return m;
    });
}

async function submitComment() {
    const token = localStorage.getItem('access_token');
    if (!token) {
        alert('Войдите, чтобы комментировать');
        return;
    }
    const content = document.getElementById('commentText').value;
    if (!content) {
        alert('Введите комментарий');
        return;
    }
    const email = localStorage.getItem('user_email');
    if (!email) {
        alert('Email не найден. Перелогиньтесь.');
        return;
    }
    try {
        const resp = await authorizedFetch(`/api/videos/${videoId}/comments`, {
            method: 'POST',
            body: JSON.stringify({ email: email, content: content })
        });
        if (resp.ok) {
            document.getElementById('commentText').value = '';
            await loadComments();
        }
    } catch (err) {
        console.error(err);
        alert('Ошибка при отправке комментария');
    }
}

async function loadVideoInfo() {
    try {
        const resp = await fetch(`/api/videos/${videoId}`);
        if (resp.ok) {
            const video = await resp.json();
            const titleElem = document.getElementById('videoTitleDisplay');
            if (titleElem) titleElem.textContent = video.title;
        } else {
            const titleElem = document.getElementById('videoTitleDisplay');
            if (titleElem) titleElem.textContent = 'Видео без названия';
        }
    } catch (err) {
        console.warn('Не удалось загрузить название видео');
    }
}

function loadVideo() {
    videoId = getVideoIdFromURL();
    if (!videoId) {
        document.getElementById('playerContainer').innerHTML = '<div class="message error">ID видео не указан</div>';
        return;
    }
    const container = document.getElementById('playerContainer');
    container.innerHTML = `
        <video controls autoplay style="width:100%; background:#000;">
            <source src="/api/videos/${videoId}" type="video/mp4">
        </video>
    `;
    loadVideoInfo();
    loadStats();
    loadComments();
    const viewedKey = `viewed_${videoId}`;
    if (!sessionStorage.getItem(viewedKey)) {
        recordView();
        sessionStorage.setItem(viewedKey, 'true');
    }
}

function checkAuthForComments() {
    const token = localStorage.getItem('access_token');
    const addDiv = document.getElementById('addComment');
    const loginDiv = document.getElementById('loginToComment');
    if (token) {
        addDiv.style.display = 'block';
        loginDiv.style.display = 'none';
    } else {
        addDiv.style.display = 'none';
        loginDiv.style.display = 'block';
    }
}

document.getElementById('likeBtn').onclick = () => sendLike('like');
document.getElementById('dislikeBtn').onclick = () => sendLike('dislike');
document.getElementById('shareBtn').onclick = shareVideo;
document.getElementById('submitComment').onclick = submitComment;

const backBtnTop = document.getElementById('backBtnTop');
if (backBtnTop) {
    backBtnTop.onclick = () => {
        if (document.referrer && document.referrer.includes(window.location.host)) {
            window.history.back();
        } else {
            window.location.href = '/';
        }
    };
}
const backBtnHome = document.getElementById('backBtnHome');
if (backBtnHome) backBtnHome.onclick = () => window.location.href = '/';

loadVideo();
checkAuthForComments();