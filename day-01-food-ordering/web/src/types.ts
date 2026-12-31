export type Status =
  | "PLACED"
  | "ACCEPTED"
  | "PREPARING"
  | "READY"
  | "PICKED_UP"
  | "DELIVERED"
  | "CANCELLED";

export type Role = "customer" | "restaurant" | "rider";
export type Strategy = "nearest" | "fairest";

export interface MenuItem {
  id: string;
  name: string;
  price: number;
}

export interface Restaurant {
  id: string;
  name: string;
  menu: MenuItem[];
}

export interface Rider {
  id: string;
  name: string;
  location: { x: number; y: number };
  orderId: string;
  delivered: number;
}

export interface OrderItem {
  itemId: string;
  quantity: number;
}

export interface Order {
  id: string;
  restaurantId: string;
  lines: (OrderItem & { name: string; price: number })[];
  total: number;
  status: Status;
  riderId: string;
  actions: { to: Status; role: Role }[];
}

export interface FoodState {
  restaurants: Restaurant[];
  riders: Rider[];
  orders: Order[];
  strategy: Strategy;
}

/** Chạy một lệnh gọi API, hiện lỗi nếu có. Trả về true khi thành công. */
export type Run = (task: () => Promise<void>) => Promise<boolean>;

export const STATUS_LABEL: Record<Status, string> = {
  PLACED: "Chờ nhà hàng nhận",
  ACCEPTED: "Đã nhận đơn",
  PREPARING: "Đang nấu",
  READY: "Chờ lấy món",
  PICKED_UP: "Đang giao",
  DELIVERED: "Đã giao",
  CANCELLED: "Đã hủy",
};

export const ACTION_LABEL: Record<Status, string> = {
  PLACED: "Đặt đơn",
  ACCEPTED: "Nhận đơn",
  PREPARING: "Bắt đầu nấu",
  READY: "Nấu xong",
  PICKED_UP: "Đã lấy món",
  DELIVERED: "Đã giao xong",
  CANCELLED: "Hủy đơn",
};

const vnd = new Intl.NumberFormat("vi-VN", {
  style: "currency",
  currency: "VND",
});
export const money = (amount: number) => vnd.format(amount);
