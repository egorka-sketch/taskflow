import { useState, useEffect } from 'react';
import { Link } from 'react-router-dom';
import axios from 'axios';

export default function TaskList() {
    const [tasks, setTasks] = useState([]);
    const [loading, setLoading] = useState(true);

    // Загружаем задачи при открытии страницы
    useEffect(() => {
        const fetchTasks = async () => {
            try {
                const response = await axios.get('http://localhost:8080/tasks');
                setTasks(response.data || []);
                setLoading(false);
            } catch (err) {
                console.error('Ошибка загрузки задач:', err);
                setLoading(false);
            }
        };
        fetchTasks();
    }, []);

    if (loading) return <div style={{ textAlign: 'center', marginTop: '50px' }}>Загрузка задач...</div>;

    return (
        <div style={{ maxWidth: '800px', margin: '40px auto', padding: '0 20px', fontFamily: 'sans-serif' }}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '30px' }}>
                <h1>Мои задачи</h1>
                <Link to="/create" style={{ padding: '10px 20px', backgroundColor: '#28a745', color: 'white', borderRadius: '5px', textDecoration: 'none' }}>
                    + Новая задача
                </Link>
            </div>

            {tasks.length === 0 ? (
                <p style={{ textAlign: 'center', color: '#666' }}>У вас пока нет задач. Создайте первую!</p>
            ) : (
                <div style={{ display: 'grid', gap: '15px' }}>
                    {tasks.map(task => (
                        <div key={task.id} style={{ padding: '15px', border: '1px solid #eee', borderRadius: '8px', display: 'flex', justifyContent: 'space-between', alignItems: 'center', boxShadow: '0 2px 4px rgba(0,0,0,0.05)' }}>
                            <div>
                                <h3 style={{ margin: '0 0 5px 0' }}>{task.title}</h3>
                                <p style={{ margin: '0', fontSize: '14px', color: '#666' }}>{task.description}</p>
                                <div style={{ marginTop: '10px', fontSize: '12px' }}>
                                    <span style={{ marginRight: '15px' }}>📅 {task.due_date}</span>
                                    <span style={{
                                        padding: '2px 8px',
                                        borderRadius: '4px',
                                        backgroundColor: task.priority === 'Высокий' ? '#ffebee' : '#e3f2fd',
                                        color: task.priority === 'Высокий' ? '#c62828' : '#1565c0'
                                    }}>
                    {task.priority}
                  </span>
                                </div>
                            </div>
                            <div style={{ textAlign: 'right' }}>
                                <span style={{ fontWeight: 'bold', color: '#555' }}>{task.status}</span>
                                <br />
                                <Link to={`/tasks/${task.id}`} style={{ fontSize: '13px', color: '#007BFF', textDecoration: 'none' }}>Подробнее →</Link>
                            </div>
                        </div>
                    ))}
                </div>
            )}

            <div style={{ marginTop: '30px', textAlign: 'center' }}>
                <Link to="/profile" style={{ color: '#666', fontSize: '14px' }}>Перейти в профиль</Link>
            </div>
        </div>
    );
}