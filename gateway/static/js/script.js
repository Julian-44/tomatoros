(function() {
    
    // DOM элементы
    const videoGrid = document.getElementById('videoGrid');
    const showUploadBtn = document.getElementById('showUploadBtn');
    const uploadFormContainer = document.getElementById('uploadFormContainer');
    const uploadForm = document.getElementById('uploadForm');
    const titleInput = document.getElementById('title');
    const videoFileInput = document.getElementById('videoFile');
    const cancelUploadBtn = document.getElementById('cancelUploadBtn');
    const logoutBtn = document.getElementById('logoutBtn');
    const userEmailSpan = document.getElementById('userEmailDisplay');
    const loginHeaderBtn = document.getElementById('loginHeaderBtn');
    const uploadMessageDiv = document.getElementById('uploadMessage');

    const authModal = document.getElementById('authModal');
    const closeModal = document.querySelector('.close-modal');
    const modalLoginBtn = document.getElementById('modalLoginBtn');
    const modalRegisterBtn = document.getElementById('modalRegisterBtn');
    const modalEmail = document.getElementById('modalEmail');
    const modalPassword = document.getElementById('modalPassword');
    const modalAuthMessage = document.getElementById('modalAuthMessage');

    // === Токены ===
    function setTokens(access, refresh) {
        localStorage.setItem('access_token', access);
        localStorage.setItem('refresh_token', refresh);
    }
    function getAccessToken() {
        return localStorage.getItem('access_token');
    }
    function clearTokens() {
        localStorage.removeItem('access_token');
        localStorage.removeItem('refresh_token');
        localStorage.removeItem('user_email');
    }
    function isAuthenticated() {
        return !!getAccessToken();
    }

    function showMessage(container, text, isError = true) {
        if (!container) return;
        const msgDiv = document.createElement('div');
        msgDiv.className = `message-container ${isError ? 'error' : 'success'}`;
        msgDiv.innerText = text;
        container.innerHTML = '';
        container.appendChild(msgDiv);
        setTimeout(() => {
            if (container.firstChild === msgDiv) container.innerHTML = '';
        }, 4000);
    }

    function updateUI() {
        const isAuth = isAuthenticated();
        const email = localStorage.getItem('user_email') || '';
        if (isAuth) {
            userEmailSpan.textContent = email;
            loginHeaderBtn.style.display = 'none';
            logoutBtn.style.display = 'block';
            showUploadBtn.style.display = 'inline-flex';
        } else {
            userEmailSpan.textContent = '';
            loginHeaderBtn.style.display = 'block';
            logoutBtn.style.display = 'none';
            showUploadBtn.style.display = 'none';
            uploadFormContainer.style.display = 'none';
        }
    }

    function openModal() { authModal.style.display = 'flex'; }
    function closeModalFunc() {
        authModal.style.display = 'none';
        modalAuthMessage.innerHTML = '';
        modalEmail.value = '';
        modalPassword.value = '';
    }

    async function register(email, password) {
        const response = await fetch('/api/auth/register', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ email, password }),
        });
        const data = await response.json();
        if (!response.ok) throw new Error(data.message || 'Ошибка регистрации');
        return data;
    }

    async function login(email, password) {
        const response = await fetch('/api/auth/login', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ email, password }),
        });
        const data = await response.json();
        if (!response.ok) throw new Error(data.message || 'Ошибка входа');
        localStorage.setItem('user_email', email);
        return data;
    }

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
        if (!token) {
            const err = new Error('Unauthorized');
            err.status = 401;
            throw err;
        }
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
            clearTokens();
            updateUI();
            window.location.href = '/';
            throw new Error('Session expired, please login again');
        }
        return response;
    }

    async function uploadVideo(title, file) {
        const formData = new FormData();
        formData.append('title', title);
        formData.append('video', file);
        const token = localStorage.getItem('access_token');
        const response = await fetch('/api/videos/upload', {
            method: 'POST',
            headers: {
                'Authorization': `Bearer ${token}`
                // НЕ ставим Content-Type — браузер сам выставит multipart/form-data
            },
            body: formData
        });
        const data = await response.json();
        if (!response.ok) throw new Error(data.error || data.message || 'Ошибка загрузки');
        return data;
    }

    async function fetchVideos() {
        const response = await fetch('/api/videos');
        if (!response.ok) throw new Error('Не удалось загрузить видео');
        return await response.json();
    }

    function formatDuration(seconds) {
        if (!seconds || isNaN(seconds)) return '0:00';
        const mins = Math.floor(seconds / 60);
        const secs = Math.floor(seconds % 60);
        return `${mins}:${secs.toString().padStart(2, '0')}`;
    }

    function renderVideoGrid(videos) {
        if (!videoGrid) return;
        if (!videos.length) {
            videoGrid.innerHTML = '<div style="grid-column:1/-1; text-align:center; padding: 3rem; background: #f8fafc; border-radius: 2rem;">✨ Пока нет видео. Загрузите первый ролик! ✨</div>';
            return;
        }
        videoGrid.innerHTML = '';
        videos.forEach(video => {
            const card = document.createElement('div');
            card.className = 'video-card';
            card.addEventListener('click', () => {
                window.location.href = `/video/${video.id}`;
            });
            const img = document.createElement('img');
            img.src = `/api/videos/${video.id}/thumbnail`;
            img.alt = video.title;
            img.onerror = () => { img.src = 'data:image/svg+xml,%3Csvg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 9" fill="%23333"%3E%3Crect width="100%25" height="100%25" fill="%231e293b"/%3E%3Ctext x="50%25" y="50%25" dominant-baseline="middle" text-anchor="middle" fill="%2394a3b8"%3E🎬%3C/text%3E%3C/svg%3E'; };
            const info = document.createElement('div');
            info.className = 'info';
            const titleDiv = document.createElement('div');
            titleDiv.className = 'title';
            titleDiv.textContent = video.title;
            const durationDiv = document.createElement('div');
            durationDiv.className = 'duration';
            durationDiv.textContent = formatDuration(video.duration);
            const stats = video.stats || { views: 0, likes: 0, shares: 0 };
            const statsDiv = document.createElement('div');
            statsDiv.className = 'stats';
            statsDiv.innerHTML = `
                <span>👁️ ${stats.views || 0}</span>
                <span>👍 ${stats.likes || 0}</span>
                <span>🔁 ${stats.shares || 0}</span>
            `;
            info.appendChild(titleDiv);
            info.appendChild(durationDiv);
            info.appendChild(statsDiv);
            card.appendChild(img);
            card.appendChild(info);
            videoGrid.appendChild(card);
        });
    }

    async function loadAndRenderVideos() {
        try {
            const videos = await fetchVideos();
            renderVideoGrid(videos);
        } catch (err) {
            if (videoGrid) videoGrid.innerHTML = `<div class="message-container error">${err.message}</div>`;
        }
    }

    loginHeaderBtn.onclick = openModal;
    closeModal.onclick = closeModalFunc;
    window.onclick = (event) => {
        if (event.target === authModal) closeModalFunc();
    };

    modalLoginBtn.addEventListener('click', async () => {
        const email = modalEmail.value.trim();
        const password = modalPassword.value;
        try {
            const { access_token, refresh_token } = await login(email, password);
            setTokens(access_token, refresh_token);
            showMessage(modalAuthMessage, 'Вход выполнен!', false);
            closeModalFunc();
            updateUI();
            loadAndRenderVideos();
        } catch (err) {
            showMessage(modalAuthMessage, err.message);
        }
    });

    modalRegisterBtn.addEventListener('click', async () => {
        const email = modalEmail.value.trim();
        const password = modalPassword.value;
        if (password.length < 8) {
            showMessage(modalAuthMessage, 'Пароль должен быть минимум 8 символов');
            return;
        }
        try {
            await register(email, password);
            showMessage(modalAuthMessage, 'Регистрация успешна! Теперь войдите.', false);
        } catch (err) {
            showMessage(modalAuthMessage, err.message);
        }
    });

    logoutBtn.addEventListener('click', () => {
        clearTokens();
        updateUI();
        loadAndRenderVideos();
        uploadFormContainer.style.display = 'none';
        showUploadBtn.style.display = 'none';
    });

    showUploadBtn.addEventListener('click', () => {
        if (!isAuthenticated()) {
            alert('Необходимо войти, чтобы загружать видео');
            return;
        }
        uploadFormContainer.style.display = 'block';
        showUploadBtn.style.display = 'none';
    });

    cancelUploadBtn.addEventListener('click', () => {
        uploadFormContainer.style.display = 'none';
        showUploadBtn.style.display = 'block';
        uploadForm.reset();
        uploadMessageDiv.innerHTML = '';
    });

    uploadForm.addEventListener('submit', async (e) => {
        e.preventDefault();
        if (!isAuthenticated()) {
            alert('Необходимо войти, чтобы загружать видео');
            return;
        }
        if (!titleInput.value || !videoFileInput.files[0]) {
            showMessage(uploadMessageDiv, 'Заполните название и выберите файл');
            return;
        }
        try {
            await uploadVideo(titleInput.value, videoFileInput.files[0]);
            showMessage(uploadMessageDiv, '🎉 Видео опубликовано!', false);
            uploadForm.reset();
            uploadFormContainer.style.display = 'none';
            showUploadBtn.style.display = 'block';
            await loadAndRenderVideos();
        } catch (err) {
            showMessage(uploadMessageDiv, err.message);
        }
    });

    document.getElementById('videoApp').style.display = 'block';
    updateUI();
    loadAndRenderVideos();
})();