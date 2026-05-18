import ReactDOM from 'react-dom/client';
import './style.css';

// Simple landing hero component
function Hero() {
  return (
    <section className="hero">
      <div className="hero-container">
        <h1 className="hero-title">
          Shape Your Digital Future
        </h1>
        <p className="hero-subtitle">
          Build stunning experiences with modern tools and elegant design.
          Start your journey today and transform ideas into reality.
        </p>
        <div className="hero-buttons">
          <button className="btn btn-primary">Get Started</button>
          <button className="btn btn-secondary">Learn More</button>
        </div>
      </div>
    </section>
  );
}

// Mount the hero component to the root element
ReactDOM.createRoot(document.getElementById('app')!).render(<Hero />);