// src/main.jsx
import ReactDOM from 'react-dom/client';
import { RouterProvider } from 'react-router-dom';
import './style.css';
import { router } from './routes/router';

ReactDOM.createRoot(document.getElementById('app')!).render(
  <RouterProvider router={router} />
);