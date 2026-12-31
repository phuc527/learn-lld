import { setStrategy } from "./api";
import { OrderCard } from "./OrderCard";
import type { FoodState, Run, Strategy } from "./types";

interface Props {
  state: FoodState;
  disabled: boolean;
  run: Run;
}

export function RiderPanel({ state, disabled, run }: Props) {
  return (
    <section className="panel" aria-labelledby="rider-title">
      <h2 id="rider-title" tabIndex={-1}>
        Tài xế
      </h2>
      <label className="field">
        Cách gán đơn
        <select
          value={state.strategy}
          disabled={disabled}
          onChange={(event) => {
            const next = event.target.value as Strategy;
            run(() => setStrategy(next));
          }}
        >
          <option value="nearest">Gần nhà hàng nhất</option>
          <option value="fairest">Giao ít đơn nhất</option>
        </select>
      </label>

      {state.riders.map((rider) => {
        const order = state.orders.find((o) => o.id === rider.orderId);
        return (
          <div key={rider.id} className="rider">
            <div className="row">
              <h3>{rider.name}</h3>
              <small>
                Vị trí ({rider.location.x}, {rider.location.y}), đã giao{" "}
                {rider.delivered} đơn
              </small>
            </div>
            {order ? (
              <ul className="orders">
                <OrderCard
                  order={order}
                  role="rider"
                  disabled={disabled}
                  run={run}
                />
              </ul>
            ) : (
              <p className="empty">Đang rảnh, chờ đơn nấu xong.</p>
            )}
          </div>
        );
      })}
    </section>
  );
}
