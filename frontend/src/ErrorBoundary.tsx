import { Component, type ReactNode } from "react";

export class ErrorBoundary extends Component<{ children: ReactNode }> {
  state = { failed: false };

  static getDerivedStateFromError() {
    return { failed: true };
  }

  render() {
    if (!this.state.failed) return this.props.children;
    return (
      <main className="workspace">
        <section className="panel grid gap-4" role="alert">
          <h1>Не удалось открыть кабинет</h1>
          <p>
            При отображении страницы возникла ошибка. Попробуйте загрузить её
            ещё раз.
          </p>
          <button
            type="button"
            className="button primary justify-self-start"
            onClick={() => window.location.reload()}
          >
            Перезагрузить страницу
          </button>
        </section>
      </main>
    );
  }
}
