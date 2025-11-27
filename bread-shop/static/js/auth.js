
// Auth JavaScript module
const Auth = {
    // Base URL for API
    baseUrl: '/api/auth',

    // Current user info
    currentUser: null,

    // Initialize auth module
    init() {
        this.checkAuthStatus();
        this.setupEventListeners();
        this.setupFormValidation();
    },

    // Check if user is authenticated
    async checkAuthStatus() {
        try {
            const response = await fetch(`${this.baseUrl}/me`, {
                method: 'GET',
                headers: {
                    'Authorization': `Bearer ${this.getToken()}`
                }
            });

            if (response.ok) {
                const data = await response.json();
                this.currentUser = data.user;
                this.updateUI();
            } else {
                this.removeToken();
            }
        } catch (error) {
            console.error('Error checking auth status:', error);
            this.removeToken();
        }
    },

    // Setup event listeners
    setupEventListeners() {
        // Login form
        const loginForm = document.getElementById('login-form');
        if (loginForm) {
            loginForm.addEventListener('submit', this.handleLogin.bind(this));
        }

        // Register form
        const registerForm = document.getElementById('register-form');
        if (registerForm) {
            registerForm.addEventListener('submit', this.handleRegister.bind(this));
        }

        // Change password form
        const changePasswordForm = document.getElementById('change-password-form');
        if (changePasswordForm) {
            changePasswordForm.addEventListener('submit', this.handleChangePassword.bind(this));
        }

        // Reset password request form
        const resetPasswordRequestForm = document.getElementById('reset-password-request-form');
        if (resetPasswordRequestForm) {
            resetPasswordRequestForm.addEventListener('submit', this.handleResetPasswordRequest.bind(this));
        }

        // Reset password form
        const resetPasswordForm = document.getElementById('reset-password-form');
        if (resetPasswordForm) {
            resetPasswordForm.addEventListener('submit', this.handleResetPassword.bind(this));
        }

        // Profile form
        const profileForm = document.getElementById('profile-form');
        if (profileForm) {
            profileForm.addEventListener('submit', this.handleProfileUpdate.bind(this));
        }

        // Logout button
        const logoutButton = document.getElementById('logout-button');
        if (logoutButton) {
            logoutButton.addEventListener('click', this.handleLogout.bind(this));
        }
    },

    // Setup form validation
    setupFormValidation() {
        // Add custom validation rules if needed
        const forms = document.querySelectorAll('.needs-validation');
        Array.from(forms).forEach(form => {
            form.addEventListener('submit', event => {
                if (!form.checkValidity()) {
                    event.preventDefault();
                    event.stopPropagation();
                }
                form.classList.add('was-validated');
            }, false);
        });
    },

    // Handle login
    async handleLogin(event) {
        event.preventDefault();
        const form = event.target;
        const submitButton = form.querySelector('button[type="submit"]');
        const originalText = submitButton.innerHTML;

        // Show loading state
        submitButton.disabled = true;
        submitButton.innerHTML = '<span class="spinner"></span> جاري تسجيل الدخول...';

        // Get form data
        const formData = new FormData(form);
        const loginData = {
            username: formData.get('username'),
            password: formData.get('password'),
            remember_me: formData.get('remember_me') === 'on'
        };

        try {
            const response = await fetch(`${this.baseUrl}/login`, {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json'
                },
                body: JSON.stringify(loginData)
            });

            const data = await response.json();

            if (response.ok) {
                // Save token
                this.setToken(data.token, loginData.remember_me);

                // Update user info
                this.currentUser = data.user;
                this.updateUI();

                // Show success message
                this.showMessage('success', data.message || 'تم تسجيل الدخول بنجاح');

                // Redirect to dashboard or home
                setTimeout(() => {
                    window.location.href = '/dashboard';
                }, 1000);
            } else {
                // Show error message
                this.showMessage('danger', data.error || 'فشل تسجيل الدخول');
            }
        } catch (error) {
            console.error('Login error:', error);
            this.showMessage('danger', 'حدث خطأ أثناء تسجيل الدخول');
        } finally {
            // Restore button state
            submitButton.disabled = false;
            submitButton.innerHTML = originalText;
        }
    },

    // Handle registration
    async handleRegister(event) {
        event.preventDefault();
        const form = event.target;
        const submitButton = form.querySelector('button[type="submit"]');
        const originalText = submitButton.innerHTML;

        // Show loading state
        submitButton.disabled = true;
        submitButton.innerHTML = '<span class="spinner"></span> جاري إنشاء الحساب...';

        // Get form data
        const formData = new FormData(form);
        const registerData = {
            username: formData.get('username'),
            email: formData.get('email'),
            first_name: formData.get('first_name'),
            last_name: formData.get('last_name'),
            phone: formData.get('phone'),
            address: formData.get('address'),
            password: formData.get('password'),
            password2: formData.get('password2')
        };

        try {
            const response = await fetch(`${this.baseUrl}/register`, {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json'
                },
                body: JSON.stringify(registerData)
            });

            const data = await response.json();

            if (response.ok) {
                // Save token
                this.setToken(data.token, false);

                // Update user info
                this.currentUser = data.user;
                this.updateUI();

                // Show success message
                this.showMessage('success', data.message || 'تم إنشاء الحساب بنجاح');

                // Redirect to dashboard or home
                setTimeout(() => {
                    window.location.href = '/dashboard';
                }, 1000);
            } else {
                // Show error message
                this.showMessage('danger', data.error || 'فشل إنشاء الحساب');
            }
        } catch (error) {
            console.error('Registration error:', error);
            this.showMessage('danger', 'حدث خطأ أثناء إنشاء الحساب');
        } finally {
            // Restore button state
            submitButton.disabled = false;
            submitButton.innerHTML = originalText;
        }
    },

    // Handle change password
    async handleChangePassword(event) {
        event.preventDefault();
        const form = event.target;
        const submitButton = form.querySelector('button[type="submit"]');
        const originalText = submitButton.innerHTML;

        // Show loading state
        submitButton.disabled = true;
        submitButton.innerHTML = '<span class="spinner"></span> جاري تغيير كلمة المرور...';

        // Get form data
        const formData = new FormData(form);
        const passwordData = {
            current_password: formData.get('current_password'),
            new_password: formData.get('new_password'),
            confirm_password: formData.get('confirm_password')
        };

        try {
            const response = await fetch(`${this.baseUrl}/change-password`, {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                    'Authorization': `Bearer ${this.getToken()}`
                },
                body: JSON.stringify(passwordData)
            });

            const data = await response.json();

            if (response.ok) {
                // Show success message
                this.showMessage('success', data.message || 'تم تغيير كلمة المرور بنجاح');

                // Reset form
                form.reset();
            } else {
                // Show error message
                this.showMessage('danger', data.error || 'فشل تغيير كلمة المرور');
            }
        } catch (error) {
            console.error('Change password error:', error);
            this.showMessage('danger', 'حدث خطأ أثناء تغيير كلمة المرور');
        } finally {
            // Restore button state
            submitButton.disabled = false;
            submitButton.innerHTML = originalText;
        }
    },

    // Handle reset password request
    async handleResetPasswordRequest(event) {
        event.preventDefault();
        const form = event.target;
        const submitButton = form.querySelector('button[type="submit"]');
        const originalText = submitButton.innerHTML;

        // Show loading state
        submitButton.disabled = true;
        submitButton.innerHTML = '<span class="spinner"></span> جاري إرسال الرابط...';

        // Get form data
        const formData = new FormData(form);
        const resetData = {
            email: formData.get('email')
        };

        try {
            const response = await fetch(`${this.baseUrl}/reset-password-request`, {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json'
                },
                body: JSON.stringify(resetData)
            });

            const data = await response.json();

            // Always show success message to avoid revealing if email exists
            this.showMessage('info', data.message || 'تم إرسال تعليمات إعادة تعيين كلمة المرور إلى بريدك الإلكتروني');

            // Reset form
            form.reset();
        } catch (error) {
            console.error('Reset password request error:', error);
            this.showMessage('danger', 'حدث خطأ أثناء إرسال طلب إعادة تعيين كلمة المرور');
        } finally {
            // Restore button state
            submitButton.disabled = false;
            submitButton.innerHTML = originalText;
        }
    },

    // Handle reset password
    async handleResetPassword(event) {
        event.preventDefault();
        const form = event.target;
        const submitButton = form.querySelector('button[type="submit"]');
        const originalText = submitButton.innerHTML;

        // Show loading state
        submitButton.disabled = true;
        submitButton.innerHTML = '<span class="spinner"></span> جاري إعادة تعيين كلمة المرور...';

        // Get form data
        const formData = new FormData(form);
        const resetData = {
            token: formData.get('token'),
            password: formData.get('password'),
            password2: formData.get('password2')
        };

        try {
            const response = await fetch(`${this.baseUrl}/reset-password`, {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json'
                },
                body: JSON.stringify(resetData)
            });

            const data = await response.json();

            if (response.ok) {
                // Show success message
                this.showMessage('success', data.message || 'تم إعادة تعيين كلمة المرور بنجاح');

                // Redirect to login page
                setTimeout(() => {
                    window.location.href = '/auth/login';
                }, 1000);
            } else {
                // Show error message
                this.showMessage('danger', data.error || 'فشل إعادة تعيين كلمة المرور');
            }
        } catch (error) {
            console.error('Reset password error:', error);
            this.showMessage('danger', 'حدث خطأ أثناء إعادة تعيين كلمة المرور');
        } finally {
            // Restore button state
            submitButton.disabled = false;
            submitButton.innerHTML = originalText;
        }
    },

    // Handle profile update
    async handleProfileUpdate(event) {
        event.preventDefault();
        const form = event.target;
        const submitButton = form.querySelector('button[type="submit"]');
        const originalText = submitButton.innerHTML;

        // Show loading state
        submitButton.disabled = true;
        submitButton.innerHTML = '<span class="spinner"></span> جاري حفظ التغييرات...';

        // Get form data
        const formData = new FormData(form);
        const profileData = {
            first_name: formData.get('first_name'),
            last_name: formData.get('last_name'),
            phone: formData.get('phone'),
            address: formData.get('address')
        };

        // Handle avatar upload if present
        if (formData.get('avatar') && formData.get('avatar').size > 0) {
            // For file uploads, we need to use FormData instead of JSON
            const fileFormData = new FormData();
            fileFormData.append('avatar', formData.get('avatar'));

            // Add other fields
            Object.keys(profileData).forEach(key => {
                fileFormData.append(key, profileData[key]);
            });

            try {
                const response = await fetch(`${this.baseUrl}/profile`, {
                    method: 'PUT',
                    headers: {
                        'Authorization': `Bearer ${this.getToken()}`
                    },
                    body: fileFormData
                });

                const data = await response.json();

                if (response.ok) {
                    // Update user info
                    this.currentUser = data.user;
                    this.updateUI();

                    // Show success message
                    this.showMessage('success', data.message || 'تم تحديث الملف الشخصي بنجاح');
                } else {
                    // Show error message
                    this.showMessage('danger', data.error || 'فشل تحديث الملف الشخصي');
                }
            } catch (error) {
                console.error('Profile update error:', error);
                this.showMessage('danger', 'حدث خطأ أثناء تحديث الملف الشخصي');
            }
        } else {
            // No file upload, use JSON
            try {
                const response = await fetch(`${this.baseUrl}/profile`, {
                    method: 'PUT',
                    headers: {
                        'Content-Type': 'application/json',
                        'Authorization': `Bearer ${this.getToken()}`
                    },
                    body: JSON.stringify(profileData)
                });

                const data = await response.json();

                if (response.ok) {
                    // Update user info
                    this.currentUser = data.user;
                    this.updateUI();

                    // Show success message
                    this.showMessage('success', data.message || 'تم تحديث الملف الشخصي بنجاح');
                } else {
                    // Show error message
                    this.showMessage('danger', data.error || 'فشل تحديث الملف الشخصي');
                }
            } catch (error) {
                console.error('Profile update error:', error);
                this.showMessage('danger', 'حدث خطأ أثناء تحديث الملف الشخصي');
            }
        }

        // Restore button state
        submitButton.disabled = false;
        submitButton.innerHTML = originalText;
    },

    // Handle logout
    async handleLogout(event) {
        event.preventDefault();

        try {
            await fetch(`${this.baseUrl}/logout`, {
                method: 'POST',
                headers: {
                    'Authorization': `Bearer ${this.getToken()}`
                }
            });
        } catch (error) {
            console.error('Logout error:', error);
        } finally {
            // Always remove token and redirect
            this.removeToken();
            this.currentUser = null;
            this.updateUI();

            // Show success message
            this.showMessage('info', 'تم تسجيل الخروج بنجاح');

            // Redirect to home page
            setTimeout(() => {
                window.location.href = '/';
            }, 1000);
        }
    },

    // Get token from localStorage or cookie
    getToken() {
        return localStorage.getItem('authToken') || this.getCookie('authToken');
    },

    // Set token in localStorage or cookie
    setToken(token, remember = false) {
        if (remember) {
            // Use cookie with 30 days expiration
            const date = new Date();
            date.setTime(date.getTime() + (30 * 24 * 60 * 60 * 1000));
            document.cookie = `authToken=${token}; expires=${date.toUTCString()}; path=/`;
        } else {
            // Use localStorage
            localStorage.setItem('authToken', token);
        }
    },

    // Remove token from localStorage and cookie
    removeToken() {
        localStorage.removeItem('authToken');
        document.cookie = 'authToken=; expires=Thu, 01 Jan 1970 00:00:00 UTC; path=/;';
    },

    // Get cookie value
    getCookie(name) {
        const value = `; ${document.cookie}`;
        const parts = value.split(`; ${name}=`);
        if (parts.length === 2) return parts.pop().split(';').shift();
        return null;
    },

    // Show message
    showMessage(type, message) {
        // Create alert element
        const alert = document.createElement('div');
        alert.className = `alert alert-${type} alert-dismissible fade show`;
        alert.innerHTML = `
            ${message}
            <button type="button" class="btn-close" data-bs-dismiss="alert" aria-label="Close"></button>
        `;

        // Find container for alerts
        let container = document.querySelector('.auth-body');
        if (!container) {
            container = document.querySelector('.container');
        }

        // Insert alert at the beginning of container
        if (container) {
            container.insertBefore(alert, container.firstChild);

            // Auto dismiss after 5 seconds
            setTimeout(() => {
                alert.classList.remove('show');
                setTimeout(() => {
                    alert.remove();
                }, 300);
            }, 5000);
        }
    },

    // Update UI based on auth status
    updateUI() {
        // Update navigation
        const authLinks = document.querySelectorAll('.auth-link');
        const userLinks = document.querySelectorAll('.user-link');
        const userNameElements = document.querySelectorAll('.user-name');

        if (this.currentUser) {
            // Show user links and hide auth links
            authLinks.forEach(link => link.style.display = 'none');
            userLinks.forEach(link => link.style.display = 'block');

            // Update user name
            userNameElements.forEach(element => {
                element.textContent = this.currentUser.get_full_name || this.currentUser.username;
            });
        } else {
            // Show auth links and hide user links
            authLinks.forEach(link => link.style.display = 'block');
            userLinks.forEach(link => link.style.display = 'none');
        }
    }
};

// Initialize auth module when DOM is loaded
document.addEventListener('DOMContentLoaded', () => {
    Auth.init();
});
