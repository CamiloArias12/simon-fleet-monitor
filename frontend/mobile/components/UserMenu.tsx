// Header avatar and account sheet. The sheet is the logout confirmation, so a stray tap never logs out.

import Ionicons from '@expo/vector-icons/Ionicons';
import { initialsOf, type User } from '@simon/shared';
import { useState } from 'react';
import { Modal, Pressable, StyleSheet, View } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { AppText } from '@/components/ui/AppText';
import { Chip } from '@/components/ui/Chip';
import { colors, fonts, radius, space } from '@/lib/theme';

type Props = { user: User; onLogout: () => void };

export function UserMenu({ user, onLogout }: Props) {
  const [open, setOpen] = useState(false);
  const insets = useSafeAreaInsets();
  const isAdmin = user.role === 'admin';

  return (
    <>
      <Pressable onPress={() => setOpen(true)} hitSlop={8} accessibilityRole="button" accessibilityLabel={`Cuenta de ${user.name}`}
        testID="user-menu" style={({ pressed }) => ({ marginRight: 16, opacity: pressed ? 0.7 : 1 })}>
        <Avatar user={user} size={38} />
      </Pressable>

      <Modal visible={open} transparent animationType="fade" statusBarTranslucent onRequestClose={() => setOpen(false)}>
        <Pressable style={styles.backdrop} onPress={() => setOpen(false)} accessibilityLabel="Cerrar menú" />
        <View style={[styles.sheet, { paddingBottom: insets.bottom + space.lg }]} accessibilityViewIsModal>
          <View style={styles.handle} />

          <View style={styles.account}>
            <Avatar user={user} size={64} />
            <View style={{ alignItems: 'center', gap: 4 }}>
              <AppText variant="title">{user.name}</AppText>
              <AppText variant="label" color={colors.textMuted}>{user.email}</AppText>
            </View>
            <Chip label={isAdmin ? 'Administrador' : 'Solo lectura'} tone={isAdmin ? 'primary' : 'neutral'}
              icon={isAdmin ? 'shield-checkmark' : 'eye'} style={{ alignSelf: 'center' }} />
          </View>

          <Pressable onPress={() => { setOpen(false); onLogout(); }} testID="logout"
            style={({ pressed }) => [styles.logout, pressed && { backgroundColor: '#FAD7D7' }]}>
            <Ionicons name="log-out-outline" size={20} color={colors.danger} />
            <AppText variant="headline" color={colors.danger}>Cerrar sesión</AppText>
          </Pressable>
          <Pressable onPress={() => setOpen(false)} style={({ pressed }) => [styles.cancel, pressed && { backgroundColor: colors.neutralSoft }]}>
            <AppText variant="headline" color={colors.textMuted}>Cancelar</AppText>
          </Pressable>
        </View>
      </Modal>
    </>
  );
}

function Avatar({ user, size }: { user: User; size: number }) {
  const isAdmin = user.role === 'admin';
  const badge = Math.round(size * 0.46);
  return (
    <View>
      <View style={{ width: size, height: size, borderRadius: size / 2, backgroundColor: isAdmin ? colors.primary : colors.textMuted, alignItems: 'center', justifyContent: 'center' }}>
        <AppText color={colors.white} style={{ fontFamily: fonts.semibold, fontSize: size * 0.37 }}>{initialsOf(user.name)}</AppText>
      </View>
      {isAdmin && (
        <View style={{ position: 'absolute', right: -3, bottom: -3, width: badge, height: badge, borderRadius: badge / 2, backgroundColor: colors.surface, alignItems: 'center', justifyContent: 'center' }}>
          <Ionicons name="shield-checkmark" size={badge * 0.66} color={colors.primary} />
        </View>
      )}
    </View>
  );
}

const styles = StyleSheet.create({
  backdrop: { ...StyleSheet.absoluteFill, backgroundColor: 'rgba(11, 18, 32, 0.45)' },
  sheet: { position: 'absolute', left: 0, right: 0, bottom: 0, backgroundColor: colors.surface, borderTopLeftRadius: radius.xl, borderTopRightRadius: radius.xl, paddingHorizontal: space.xl, paddingTop: space.md, gap: space.md },
  handle: { alignSelf: 'center', width: 40, height: 4, borderRadius: 2, backgroundColor: colors.border, marginBottom: space.sm },
  account: { alignItems: 'center', gap: space.md, paddingVertical: space.md },
  logout: { flexDirection: 'row', gap: space.sm, alignItems: 'center', justifyContent: 'center', backgroundColor: colors.dangerSoft, borderRadius: radius.md, paddingVertical: 14 },
  cancel: { alignItems: 'center', borderRadius: radius.md, paddingVertical: 14 },
});
