import {test} from 'node:test';
import assert from 'node:assert/strict';
import {shortcutAction} from '../ui/shortcuts.mjs';
const key=(key,extra={})=>({key,...extra});
test('B/S open existing review actions only',()=>{assert.equal(shortcutAction(key('b')),'buy');assert.equal(shortcutAction(key('s')),'sell');assert.equal(shortcutAction(key('Enter')),null);});
test('typing, modal, lost focus and disabled shortcuts are blocked',()=>{for(const c of [{editing:true},{modal:true},{focused:false},{visible:false},{enabled:false}])assert.equal(shortcutAction(key('b'),c),null);});
test('repeat, composition and modifiers blocked',()=>{for(const c of [{repeat:true},{isComposing:true},{altKey:true},{ctrlKey:true},{metaKey:true},{defaultPrevented:true}])assert.equal(shortcutAction(key('s',c)),null);});
test('lot presets and editing keys',()=>{for(const [k,a] of [['0','lot:10'],['5','lot:5'],['+','increase'],['-','decrease'],['F2','price'],['F3','lots']])assert.equal(shortcutAction(key(k)),a);});
