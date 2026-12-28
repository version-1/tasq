import { Link, useLocation } from "react-router-dom";
import { useTranslation } from "react-i18next";
import { Breadcrumb as BreadcrumbView } from "@tasq/ui/breadcrumb";
import { breadcrumbSegmentsFromPathname, type BreadcrumbSegment } from "./segments";

export function Breadcrumb({ segments }: { segments?: BreadcrumbSegment[] } = {}) {
  const { t } = useTranslation();
  const { pathname } = useLocation();
  const items = segments ?? breadcrumbSegmentsFromPathname(pathname);

  return <BreadcrumbView Link={Link} label={t("header.breadcrumb")} items={items} />;
}
