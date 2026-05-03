export type User = {
  id: string;
  username: string;
  nickname: string;
};

export type AuthSession = {
  token: string;
  user: User | null;
};

