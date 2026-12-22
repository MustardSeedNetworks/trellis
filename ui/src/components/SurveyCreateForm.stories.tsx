import { Card } from '@mustardseednetworks/ui-shared/Card';
import type { Meta, StoryObj } from '@storybook/react-vite';
import { fn } from 'storybook/test';
import { SurveyCreateForm } from './SurveyCreateForm';

const meta = {
  title: 'Surveys/SurveyCreateForm',
  component: SurveyCreateForm,
  args: { onCreated: fn() },
  // The Surveys page renders the form in a Card; the screenshot gate compares
  // the form as operators see it.
  decorators: [
    (Story) => (
      <Card title="New survey" className="max-w-md">
        <Story />
      </Card>
    ),
  ],
} satisfies Meta<typeof SurveyCreateForm>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Empty: Story = {};
