import { MenuFoodItem } from "../lib/definitions";

export default function MenuTable({
  section,
  items,
}: {
  section: string;
  items: Array<MenuFoodItem>;
}) {
  return (
    <>
      <div
        className="menu-section my-8 scrollbar-hide"
        id={section.split(" ")[0].toLowerCase()}
      >
        <h2 className="menu-section-title">{section}</h2>
        <table className="menu-table mx-auto w-full max-w-3xl">
          <tbody>
            {items.map((item) => (
              <tr key={item.english_name}>
                <td className="px-4 text-left align-middle">
                  <span>{item.chinese_name}</span>
                </td>
                <td className="px-4 align-middle text-left">
                  {item.english_name}
                </td>
                <td className="px-4 align-middle text-right">{item.price}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </>
  );
}
