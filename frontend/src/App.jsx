import { BrowserRouter, Routes, Route } from 'react-router-dom';
import Login from './Login';
import Register from './Register';
import TaskList from './TaskList';
import CreateTask from './CreateTask';
import TaskView from './TaskView'; // Новый импорт
import Profile from './Profile';   // Новый импорт

function App() {
    return (
        <BrowserRouter>
            <Routes>
                <Route path="/" element={<Login />} />
                <Route path="/register" element={<Register />} />
                <Route path="/tasks" element={<TaskList />} />
                <Route path="/create" element={<CreateTask />} />
                <Route path="/tasks/:id" element={<TaskView />} />
                <Route path="/profile" element={<Profile />} />
            </Routes>
        </BrowserRouter>
    );
}

export default App;