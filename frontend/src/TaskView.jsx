import { useState, useEffect } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import axios from 'axios';

export default function TaskView() {
    const { id } = useParams();
    const navigate = useNavigate();
    const [task, setTask] = useState(null);

    useEffect(() => {
        axios.get(`http://localhost:8080/tasks/${id}`)
            .then(res => setTask(res.data))
            .catch(() => alert("Задача не найдена"));
    }, [id]);

    const updateStatus = async (newStatus) => {
        try {
            await axios.patch(`http://localhost:8080/tasks/${id}/status`, { status: newStatus });
            setTask({ ...task, status: newStatus });
        } catch (err) { alert("Ошибка обновления статуса"); }
    };

    const deleteTask = async () => {
        if (window.confirm("Удалить эту задачу?")) {
            await axios.delete(`http://localhost:8080/tasks/${id}`);
            navigate('/tasks');
        }
    };

    if (!task) return <div style={{ padding: '20px' }}>Загрузка...</div>;

    return (
        <div style={{ maxWidth: '600px', margin: '40px auto', padding: '20px', border: '1px solid #ddd', borderRadius: '12px', fontFamily: 'sans-serif' }}>
            <button onClick={() => navigate('/tasks')} style={{ marginBottom: '20px', cursor: 'pointer' }}>← Назад к списку</button>

            <h2 style={{ margin: '0 0 10px 0' }}>{task.title}</h2>
            <p style={{ color: '#666', lineHeight: '1.5' }}>{task.description}</p>

            <div style={{ background: '#f9f9f9', padding: '15px', borderRadius: '8px', margin: '20px 0' }}>
                <p><strong>Дедлайн:</strong> {task.due_date}</p>
                <p><strong>Приоритет:</strong> {task.priority}</p>
                <p><strong>Текущий статус:</strong> <span style={{ color: '#007BFF', fontWeight: 'bold' }}>{task.status}</span></p>
            </div>

            <div style={{ display: 'flex', gap: '10px', marginBottom: '20px' }}>
                <button onClick={() => updateStatus('В работе')} style={{ flex: 1, padding: '10px', backgroundColor: '#ffc107', border: 'none', borderRadius: '5px', cursor: 'pointer' }}>В работу</button>
                <button onClick={() => updateStatus('Завершена')} style={{ flex: 1, padding: '10px', backgroundColor: '#28a745', color: 'white', border: 'none', borderRadius: '5px', cursor: 'pointer' }}>Завершить</button>
            </div>

            <button onClick={deleteTask} style={{ width: '100%', padding: '10px', backgroundColor: '#dc3545', color: 'white', border: 'none', borderRadius: '5px', cursor: 'pointer' }}>Удалить задачу</button>
        </div>
    );
}