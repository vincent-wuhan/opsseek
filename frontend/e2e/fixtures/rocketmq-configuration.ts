import { mount } from 'svelte';
import '../../src/app.css';
import '../../src/components/components.css';
import '../../src/features/resource/resource.css';
import RocketMQConnectionStep from '../../src/features/resource/RocketMQConnectionStep.svelte';

mount(RocketMQConnectionStep, { target: document.getElementById('fixture')! });
