import { useState } from 'react';
import { Card, CardContent } from '@/components/ui/card';
import { Progress } from '@/components/ui/progress';
import { Step1Cliente } from './Step1Cliente';
import { Step2Dimensiones } from './Step2Dimensiones';
import { Step3Materiales } from './Step3Materiales';
import { Step4Resumen } from './Step4Resumen';
import type { WizardData, CotizacionFormData } from '../../types/schemas';

const STEPS = [
  { title: 'Cliente', description: 'Seleccionar o crear cliente' },
  { title: 'Dimensiones', description: 'Especificar medidas del DVH' },
  { title: 'Materiales', description: 'Seleccionar vidrios y accesorios' },
  { title: 'Resumen', description: 'Confirmar y crear cotización' },
];

export function CotizacionWizard() {
  const [currentStep, setCurrentStep] = useState(0);
  const [formData, setFormData] = useState<WizardData>({});

  const progress = ((currentStep + 1) / STEPS.length) * 100;

  const handleNext = (data: Partial<WizardData>) => {
    setFormData({ ...formData, ...data });
    setCurrentStep((prev) => Math.min(prev + 1, STEPS.length - 1));
  };

  const handleBack = () => {
    setCurrentStep((prev) => Math.max(prev - 1, 0));
  };

  return (
    <div className="max-w-4xl mx-auto space-y-6">
      {/* Progress Header */}
      <div>
        <div className="flex justify-between mb-2">
          {STEPS.map((step, index) => (
            <div
              key={index}
              className={`text-sm ${
                index <= currentStep
                  ? 'text-primary font-semibold'
                  : 'text-muted-foreground'
              }`}
            >
              <div className="flex flex-col items-center">
                <span className="mb-1">{index + 1}</span>
                <span className="hidden sm:block">{step.title}</span>
              </div>
            </div>
          ))}
        </div>
        <Progress value={progress} className="h-2" />
        <p className="text-sm text-muted-foreground mt-2 text-center">
          {STEPS[currentStep].description}
        </p>
      </div>

      {/* Step Content */}
      <Card>
        <CardContent className="pt-6">
          {currentStep === 0 && (
            <Step1Cliente initialData={formData} onNext={handleNext} />
          )}
          {currentStep === 1 && (
            <Step2Dimensiones
              initialData={formData}
              onNext={handleNext}
              onBack={handleBack}
            />
          )}
          {currentStep === 2 && (
            <Step3Materiales
              initialData={formData}
              onNext={handleNext}
              onBack={handleBack}
            />
          )}
          {currentStep === 3 && (
            <Step4Resumen
              data={formData as CotizacionFormData}
              onBack={handleBack}
            />
          )}
        </CardContent>
      </Card>
    </div>
  );
}
