import { useState } from "react";

// A button that counts its clicks.
export default function Counter({ label }) {
  const [count, setCount] = useState(0);
  return (
    <button className="counter" onClick={() => setCount(count + 1)}>
      {label}: {count} &times;
    </button>
  );
}
