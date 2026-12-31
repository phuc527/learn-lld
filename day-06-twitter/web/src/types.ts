export type Strategy = "pull" | "push";

export interface User {
  id: string;
  name: string;
}

export interface Tweet {
  id: number; // Tăng dần: ID lớn hơn là mới hơn.
  author: User;
  text: string;
  createdAt: string;
}

export interface Person extends User {
  followers: number;
  following: boolean;
}

export interface Page {
  tweets: Tweet[];
  nextBefore: number; // 0 là hết.
  cost: { lists: number; tweets: number };
}

export interface Posted {
  tweet: Tweet;
  writes: Record<Strategy, number>;
}
