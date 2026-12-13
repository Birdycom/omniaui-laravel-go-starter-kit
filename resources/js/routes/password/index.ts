import { route } from '@/lib/route';

export const request = route('/forgot-password');
export const email = route('/forgot-password', 'post');
export const update = route('/reset-password', 'post');
