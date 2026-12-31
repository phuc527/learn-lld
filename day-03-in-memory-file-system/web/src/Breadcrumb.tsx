interface Props {
  path: string;
  onOpen: (path: string) => void;
}

export function Breadcrumb({ path, onOpen }: Props) {
  const names = path.split("/").filter(Boolean);
  const crumbs = [
    { name: "Gốc", path: "/" },
    ...names.map((name, index) => ({
      name,
      path: `/${names.slice(0, index + 1).join("/")}`,
    })),
  ];
  return (
    <nav aria-label="Đường dẫn">
      <ol className="crumbs">
        {crumbs.map((crumb) => (
          <li key={crumb.path}>
            <button
              className="link"
              aria-current={crumb.path === path ? "page" : undefined}
              onClick={() => onOpen(crumb.path)}
            >
              {crumb.name}
            </button>
          </li>
        ))}
      </ol>
    </nav>
  );
}
