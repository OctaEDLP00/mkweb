import { Preloader } from './scenes/Preloader.js';
import { AUTO, Scale } from 'phaser';

/**
 * @type {import('phaser').Types.Core.GameConfig}
 */
export const config = {
  title: 'Phaser 3 JavaScript Template',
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
};
