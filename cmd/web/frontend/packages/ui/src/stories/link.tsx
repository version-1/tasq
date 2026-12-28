import type { NavigationLink } from "../navigation";

export const StoryLink: NavigationLink = ({ to, ...props }) => <a href={to} {...props} />;
