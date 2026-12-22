import { CommandPalette as SharedCommandPalette } from '@mustardseednetworks/ui-shared/CommandPalette';
import { Languages } from 'lucide-react';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { useNavigate } from 'react-router';
import { languages } from '@/i18n';
import { useNavGroups } from '../navGroups';

/**
 * Keyboard-first palette: Cmd+K on macOS, Ctrl+K elsewhere. It lists every
 * route the rail offers and switches the language. The theme switch is not
 * here on purpose: the rail's quick toggle and Settings both own it, and a
 * third place to change it is not a need. The shared palette requires its
 * Settings, Help and theme labels even with those actions left out.
 */
export function CommandPalette() {
  const { t, i18n } = useTranslation('common');
  const navigate = useNavigate();
  const navGroups = useNavGroups();
  const [open, setOpen] = useState(false);

  return (
    <SharedCommandPalette
      open={open}
      onOpenChange={setOpen}
      // The rail's groups carry no header, so the palette shows them as one.
      groups={[
        {
          id: 'navigate',
          label: t('commandPalette.navigate'),
          items: navGroups.flatMap((group) => group.items),
        },
      ]}
      navigate={navigate}
      onNavigateError={(error, path) => console.error('navigation failed', path, error)}
      labels={{
        dialog: t('commandPalette.dialogLabel'),
        close: t('commandPalette.closeAriaLabel'),
        placeholder: t('commandPalette.inputPlaceholder'),
        escape: t('commandPalette.escKey'),
        empty: t('commandPalette.noMatches'),
        actions: t('commandPalette.actions'),
        openSettings: t('settings.title'),
        openHelp: t('rail.help'),
        switchToLight: t('accessibility.switchToLightTheme'),
        switchToDark: t('accessibility.switchToDarkTheme'),
      }}
      extraActions={languages
        .filter((language) => language.code !== i18n.resolvedLanguage)
        .map((language) => ({
          id: `language-${language.code}`,
          label: t('commandPalette.switchLanguage', {
            language: language.nativeLabel,
          }),
          icon: Languages,
          perform: () => void i18n.changeLanguage(language.code),
        }))}
    />
  );
}
