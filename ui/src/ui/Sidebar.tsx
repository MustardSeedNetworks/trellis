/**
 * The shared rail, and the phone menu that replaces it below `lg`. What they
 * look like and do lives in ui-shared (`AppRail`, `MobileNav`), the same in
 * every product; Trellis passes its pages, its mark and its texts.
 */

import type { AppNavLinkProps, AppNavProps } from '@mustardseednetworks/ui-shared/AppNav';
import { AppRail } from '@mustardseednetworks/ui-shared/AppRail';
import { MobileNav } from '@mustardseednetworks/ui-shared/MobileNav';
import type { RailStatus } from '@mustardseednetworks/ui-shared/RailFooter';
import type { ConnectionState } from '@mustardseednetworks/ui-shared/useConnectionStatus';
import { useTranslation } from 'react-i18next';
import { Link, useLocation } from 'react-router';
import { loadSiblings } from '@/lib/fleet';
import { safeStorage } from '@/lib/storage';
import { useAuth } from '@/ui/AuthGate';
import msnLogo from '../assets/msn-logo.svg';
import { useTheme } from '../hooks/useTheme';
import { useNavGroups } from '../navGroups';
import { ProductMark } from './ProductMark';

interface SidebarProps {
  version?: string;
  /** Whether the daemon answers, from the shell's one probe. */
  connection: ConnectionState;
  /** Opens the current page's help. The rail only asks; the shell owns the drawer. */
  onOpenHelp: () => void;
  /** Opens the Settings drawer. The rail only asks; the shell owns the drawer. */
  onOpenSettings: () => void;
}

const renderNavLink = ({ href, ...props }: AppNavLinkProps) => <Link to={href} {...props} />;

export function Sidebar({ version, connection, onOpenHelp, onOpenSettings }: SidebarProps) {
  const { t } = useTranslation('common');
  const { t: tPages } = useTranslation('pages');
  const { pathname } = useLocation();
  const { signOut } = useAuth();
  const { isDark, toggleTheme } = useTheme();
  const groups = useNavGroups();

  // While the first probe is pending there is no verdict, and the footer takes
  // none rather than a fifth word for "not yet".
  let status: RailStatus | undefined;
  if (connection === 'connected') {
    status = {
      state: 'connected',
      label: t('rail.status.connected'),
      detail: t('rail.statusDetail.connected'),
    };
  } else if (connection === 'disconnected') {
    status = {
      state: 'disconnected',
      label: t('rail.status.disconnected'),
      detail: t('rail.statusDetail.disconnected'),
    };
  }

  const nav: AppNavProps = {
    groups,
    currentPath: pathname,
    renderLink: renderNavLink,
    // allow-hardcoded: product name, not copy.
    brand: { mark: <ProductMark />, name: 'Trellis' },
    footer: {
      status,
      apps: { label: t('rail.apps'), load: loadSiblings },
      help: { label: t('rail.help'), onClick: onOpenHelp },
      settings: { label: t('settings.title'), onClick: onOpenSettings },
      theme: {
        label: isDark
          ? t('accessibility.switchToLightTheme')
          : t('accessibility.switchToDarkTheme'),
        onClick: toggleTheme,
        isDark,
      },
      signOut: { label: tPages('login.signOut'), onClick: signOut },
      ...(version ? { version: { value: version, label: t('labels.version') } } : {}),
      mark: { src: msnLogo, name: t('rail.company') },
    },
    labels: {
      navigation: t('accessibility.navigationRail'),
      menu: t('accessibility.navigationMenu'),
      openMenu: t('accessibility.openMenu'),
      closeMenu: t('accessibility.closeMenu'),
      collapse: t('accessibility.collapseSidebar'),
      expand: t('accessibility.expandSidebar'),
    },
  };

  return (
    <>
      <MobileNav {...nav} />
      <AppRail {...nav} storage={safeStorage} />
    </>
  );
}
