import { addons } from 'storybook/manager-api';
import { create } from 'storybook/theming';

addons.setConfig({
  theme: create({
    base: 'dark',
    brandTitle: 'Birthseed UI Catalog',
    brandTarget: '_self',
    colorPrimary: '#3FB978',
    colorSecondary: '#3FB978',
    appBg: '#0D1117',
    appContentBg: '#161B22',
    appBorderColor: '#2B3442',
    textColor: '#E6EDF3',
    barBg: '#0D1117',
    barTextColor: '#9BA7B4',
    barSelectedColor: '#3FB978',
  }),
});
