// Guarda o token de login no lugar seguro do celular (Keychain no iPhone,
// Keystore no Android). No navegador (modo web, só para testes) usa o localStorage.
import { Platform } from 'react-native';
import * as SecureStore from 'expo-secure-store';

export const armazenamento = {
  async ler(chave: string): Promise<string | null> {
    if (Platform.OS === 'web') return globalThis.localStorage?.getItem(chave) ?? null;
    return SecureStore.getItemAsync(chave);
  },
  async gravar(chave: string, valor: string) {
    if (Platform.OS === 'web') return globalThis.localStorage?.setItem(chave, valor);
    await SecureStore.setItemAsync(chave, valor);
  },
  async apagar(chave: string) {
    if (Platform.OS === 'web') return globalThis.localStorage?.removeItem(chave);
    await SecureStore.deleteItemAsync(chave);
  },
};
