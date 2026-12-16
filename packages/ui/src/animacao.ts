import { Platform } from 'react-native';

/** O driver nativo de animação não existe no navegador. */
export const usarDriverNativo = Platform.OS !== 'web';
