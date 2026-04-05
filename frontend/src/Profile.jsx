import { useNavigate } from 'react-router-dom';

export default function Profile() {
    const navigate = useNavigate();

    // В реальном приложении данные берутся из localStorage или контекста после логина
    // Для лабы можно сделать заглушку или вытянуть данные последнего вошедшего
    const user = {
        name: "Егор",
        login: "egorka",
        email: "egor@taskflow.ru",
        role: "Разработчик"
    };

    const handleLogout = () => {
        // Очистка данных (если были) и выход
        navigate('/');
    };

    return (
        <div style={{ maxWidth: '500px', margin: '50px auto', padding: '30px', textAlign: 'center', border: '1px solid #eee', borderRadius: '15px', fontFamily: 'sans-serif', boxShadow: '0 4px 10px rgba(0,0,0,0.1)' }}>
            <div style={{ width: '100px', height: '100px', backgroundColor: '#007BFF', color: 'white', borderRadius: '50%', display: 'flex', alignItems: 'center', justifyContent: 'center', fontSize: '40px', margin: '0 auto 20px' }}>
                {user.name[0]}
            </div>
            <h2>{user.name}</h2>
            <p style={{ color: '#666' }}>@{user.login}</p>

            <div style={{ textAlign: 'left', background: '#f8f9fa', padding: '15px', borderRadius: '10px', margin: '20px 0' }}>
                <p><strong>Email:</strong> {user.email}</p>
                <p><strong>Роль:</strong> {user.role}</p>
            </div>

            <button onClick={() => navigate('/tasks')} style={{ width: '100%', padding: '12px', backgroundColor: '#6c757d', color: 'white', border: 'none', borderRadius: '8px', cursor: 'pointer', marginBottom: '10px' }}>Вернуться к задачам</button>
            <button onClick={handleLogout} style={{ width: '100%', padding: '12px', backgroundColor: 'white', color: '#dc3545', border: '1px solid #dc3545', borderRadius: '8px', cursor: 'pointer' }}>Выйти из аккаунта</button>
        </div>
    );
}