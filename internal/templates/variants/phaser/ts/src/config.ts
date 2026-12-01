import { Preloader } from './scenes/Preloader.js';
import { Types, AUTO, Scale } from 'phaser';

export const config = {
  title: 'Phaser 3 TypeScript Template',
  type: AUTO,
  width: 549,
  height: 480,
  parent: 'game-container',
  backgroundColor: '#192a56',
  pixelArt: true,
  scale: {
    mode: Scale.FIT,
    autoCenter: Scale.CENTER_BOTH
  },
  scene: [
    Preloader
  ],

} satisfies Types.Core.GameConfig;
