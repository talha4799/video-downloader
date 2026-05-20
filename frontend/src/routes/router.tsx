// src/routes.jsx
import About from '@/pages/about/about';
import Home from '@/pages/home/home';
import { createBrowserRouter } from 'react-router-dom';

export const router = createBrowserRouter([
  {
    path: '/',
    element: <Home />,
  },
  {
    path: '/about',
    element: <About />, // Create this component if needed
  },
  // Add more routes as needed
]);