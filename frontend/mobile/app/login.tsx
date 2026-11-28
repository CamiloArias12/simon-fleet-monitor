// Login screen: brand on navy, form in a bottom sheet that rises with the keyboard (Android 15+ is edge-to-edge).
// Autofill is off: the Android autofill popup kept window focus and swallowed taps on the form.

import Ionicons from '@expo/vector-icons/Ionicons';
import { isApiError, isNetworkError } from '@simon/shared';
import { StatusBar } from 'expo-status-bar';
import { useRef, useState, type ComponentProps, type ComponentRef, type ReactNode } from 'react';
import { ActivityIndicator, Image, KeyboardAvoidingView, Pressable, StyleSheet, TextInput, View } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { AppText } from '@/components/ui/AppText';
import { useSession } from '@/lib/session/session-context';
import { colors, fonts, radius, space } from '@/lib/theme';

type Focus = 'email' | 'password' | null;

const features = [
  { icon: 'map-outline', label: 'Mapa en vivo' },
  { icon: 'notifications-outline', label: 'Alertas de combustible' },
  { icon: 'cloud-offline-outline', label: 'Funciona sin conexión' },
] as const;

export default function LoginScreen() {
  const insets = useSafeAreaInsets();
  const { login } = useSession();
  const passwordRef = useRef<ComponentRef<typeof TextInput>>(null);
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [showPassword, setShowPassword] = useState(false);
  const [focus, setFocus] = useState<Focus>(null);
  const [error, setError] = useState<string | null>(null);
  const [pending, setPending] = useState(false);

  async function submit() {
    if (!email.trim() || !password) return setError('Ingresa email y contraseña.');
    setError(null);
    setPending(true);
    try {
      await login(email.trim(), password);
    } catch (err) {
      setError(loginErrorMessage(err));
      setPending(false);
    }
  }

  return (
    <View style={styles.screen}>
      <StatusBar style="light" />
      <View style={[styles.glow, { width: 420, height: 420, top: -180, right: -170, backgroundColor: '#1E3A8A', opacity: 0.45 }]} />
      <View style={[styles.glow, { width: 300, height: 300, top: 180, left: -190, backgroundColor: '#1D4ED8', opacity: 0.2 }]} />

      <KeyboardAvoidingView behavior="padding" style={{ flex: 1 }}>
        <View style={[styles.hero, { paddingTop: insets.top + space.xl }]}>
          <Image source={require('@/assets/icon.png')} style={styles.logo} accessibilityIgnoresInvertColors />
          <View style={{ alignItems: 'center', gap: 6 }}>
            <AppText variant="display" color={colors.white} style={{ fontSize: 32, lineHeight: 38 }}>Simon Fleet</AppText>
            <AppText variant="body" color="#C7D2E8">Monitoreo de tu flota en tiempo real</AppText>
          </View>
          <View style={styles.features}>
            {features.map((f) => (
              <View key={f.label} style={styles.feature}>
                <Ionicons name={f.icon} size={14} color="#DCE6FF" />
                <AppText variant="caption" color="#DCE6FF">{f.label}</AppText>
              </View>
            ))}
          </View>
        </View>

        <View style={[styles.sheet, { paddingBottom: insets.bottom + space.xl }]}>
          <View style={{ gap: 4 }}>
            <AppText variant="title" style={{ fontSize: 22, lineHeight: 28 }}>Iniciar sesión</AppText>
            <AppText variant="label" color={colors.textMuted}>Entra con tu cuenta de la empresa.</AppText>
          </View>

          <Field label="Email" icon="mail-outline" focused={focus === 'email'}>
            <TextInput value={email} onChangeText={setEmail} autoCapitalize="none" autoCorrect={false}
              keyboardType="email-address" autoComplete="off" importantForAutofill="no" returnKeyType="next"
              placeholder="tu@empresa.co" placeholderTextColor={colors.textSubtle} style={styles.input} testID="email"
              onFocus={() => setFocus('email')} onBlur={() => setFocus(null)}
              onSubmitEditing={() => passwordRef.current?.focus()} submitBehavior="submit" />
          </Field>

          <Field label="Contraseña" icon="lock-closed-outline" focused={focus === 'password'}>
            <TextInput ref={passwordRef} value={password} onChangeText={setPassword} secureTextEntry={!showPassword}
              autoComplete="off" importantForAutofill="no" returnKeyType="go"
              placeholder="Tu contraseña" placeholderTextColor={colors.textSubtle} style={styles.input} testID="password"
              onFocus={() => setFocus('password')} onBlur={() => setFocus(null)} onSubmitEditing={submit} />
            <Pressable onPress={() => setShowPassword((v) => !v)} style={styles.eye}
              accessibilityRole="button" accessibilityLabel={showPassword ? 'Ocultar contraseña' : 'Mostrar contraseña'}>
              <Ionicons name={showPassword ? 'eye-off-outline' : 'eye-outline'} size={20} color={colors.textMuted} />
            </Pressable>
          </Field>

          {error && (
            <View style={styles.error} accessibilityRole="alert">
              <Ionicons name="alert-circle" size={18} color={colors.danger} />
              <AppText variant="label" color={colors.danger} style={{ flex: 1 }}>{error}</AppText>
            </View>
          )}

          <Pressable onPress={submit} disabled={pending} testID="submit" accessibilityRole="button"
            style={({ pressed }) => [styles.button, (pressed || pending) && { backgroundColor: colors.primaryPressed }]}>
            {pending ? <ActivityIndicator color={colors.white} /> : (
              <>
                <AppText variant="headline" color={colors.white}>Ingresar</AppText>
                <Ionicons name="arrow-forward" size={18} color={colors.white} />
              </>
            )}
          </Pressable>
        </View>
      </KeyboardAvoidingView>
    </View>
  );
}

type FieldProps = { label: string; icon: ComponentProps<typeof Ionicons>['name']; focused: boolean; children: ReactNode };

function Field({ label, icon, focused, children }: FieldProps) {
  return (
    <View style={{ gap: 6 }}>
      <AppText variant="label" color={colors.text}>{label}</AppText>
      <View style={[styles.field, focused && styles.fieldFocused]}>
        <Ionicons name={icon} size={18} color={focused ? colors.primary : colors.textSubtle} />
        {children}
      </View>
    </View>
  );
}

function loginErrorMessage(err: unknown): string {
  if (isNetworkError(err)) return 'Sin conexión. Inicia sesión cuando vuelva la red.';
  if (isApiError(err) && err.status === 401) return 'Email o contraseña incorrectos.';
  if (isApiError(err) && err.status === 429) return 'Demasiados intentos. Espera unos minutos.';
  return 'No se pudo iniciar sesión. Intenta de nuevo.';
}

const styles = StyleSheet.create({
  screen: { flex: 1, backgroundColor: colors.ink, overflow: 'hidden' },
  glow: { position: 'absolute', borderRadius: radius.pill },
  hero: { flex: 1, minHeight: 0, alignItems: 'center', justifyContent: 'center', gap: space.lg, paddingHorizontal: space.xl, paddingBottom: space.xl },
  logo: { width: 76, height: 76, borderRadius: 22 },
  features: { flexDirection: 'row', flexWrap: 'wrap', justifyContent: 'center', gap: space.sm },
  feature: { flexDirection: 'row', alignItems: 'center', gap: 6, paddingHorizontal: 10, paddingVertical: 6, borderRadius: radius.pill, backgroundColor: 'rgba(255,255,255,0.08)' },
  sheet: { backgroundColor: colors.surface, borderTopLeftRadius: 28, borderTopRightRadius: 28, paddingHorizontal: space.xl, paddingTop: space.xl, gap: space.lg },
  field: { flexDirection: 'row', alignItems: 'center', gap: space.sm, height: 52, borderWidth: 1.5, borderColor: colors.border, backgroundColor: colors.surfaceMuted, borderRadius: radius.md, paddingLeft: space.md },
  fieldFocused: { borderColor: colors.primary, backgroundColor: colors.surface },
  input: { flex: 1, height: '100%', fontSize: 16, fontFamily: fonts.regular, color: colors.text },
  eye: { width: 48, height: '100%', alignItems: 'center', justifyContent: 'center' },
  error: { flexDirection: 'row', alignItems: 'center', gap: space.sm, backgroundColor: colors.dangerSoft, borderRadius: radius.md, padding: space.md },
  button: { flexDirection: 'row', gap: space.sm, alignItems: 'center', justifyContent: 'center', height: 52, backgroundColor: colors.primary, borderRadius: radius.md, marginTop: space.xs },
});
