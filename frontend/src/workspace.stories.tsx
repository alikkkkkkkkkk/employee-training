import { UserMenu } from "./ui";
import type { Meta, StoryObj } from "@storybook/react-vite";
import { MemoryRouter } from "react-router-dom";
import { OrganizationSwitcher } from "./workspace";
const meta = {
  title: "Поток/Организации/OrganizationSwitcher",
  component: OrganizationSwitcher,
  decorators: [
    (Story) => (
      <MemoryRouter>
        <div className="max-w-xs">
          <Story />
        </div>
      </MemoryRouter>
    ),
  ],
  args: {
    session: {
      user: { name: "Елена Волкова", login: "demo", role: "owner", id: 2 },
      csrf: "",
      org: 2,
      organizations: [
        { id: 2, name: "Север", role: "owner", description: "", logo: "" },
        { id: 3, name: "Спектр", role: "employee", description: "", logo: "" },
      ],
    },
    onSwitch: () => {},
  },
} satisfies Meta<typeof OrganizationSwitcher>;
export default meta;
export const Default: StoryObj<typeof meta> = {};
export const Pending: StoryObj<typeof meta> = { args: { busy: true } };

export const Account: StoryObj<typeof meta> = {
  name: "UserMenu",
  render: () => (
    <UserMenu name="Елена Волкова" role="Владелец" logout={() => {}} />
  ),
};
