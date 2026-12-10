import { useEffect, useRef, useState } from "react"
import {
  ClipboardList,
  Boxes,
  HardHat,
  ScanLine,
  ListChecks,
  UploadCloud,
  FileUp,
  Save,
  X,
  Loader2,
} from "lucide-react"

import DotGrid from "@/assets/DotGrid"
import { SidebarProvider, SidebarInset, SidebarTrigger } from "@/components/ui/sidebar"
import { AppSidebar } from "@/components/app-sidebar"
import { BentoGrid, BentoGridItem } from "@/ui/bento-grid"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import axios from "axios"
import { v4 as uuidv4 } from 'uuid';


interface materialListType{
  product_code: string
  description: string
  quantity: number
  ex_gst: number
  gst: number
  total: number
}

interface labourListType{
  id: string
  date: string
  person: string
  type: string
  from: string
  to: string
  hours: number
  total: number
  notes: string
}

interface employeeEntryType {
  id: string
  user_id: string
  employee: string
  normal_rate: number
  ot_rate: number
  payg: number
  super: number
}

export function ProjectSummaryEntry() {
  const [registerView, setRegisterView] = useState<"materials" | "labour">("materials")
  const [file, setFile] = useState<File | null>(null)
  const [previewUrl, setPreviewUrl] = useState<string | null>(null)
  const [isDraggingOver, setIsDraggingOver] = useState(false)
  const [isProcessingInvoice, setIsProcessingInvoice] = useState(false)
  const fileInputRef = useRef<HTMLInputElement>(null)
  const [projectName, setProjectName] = useState("")
  const [projectClient, setProjectClient] = useState("")
  const [projectAddress, setProjectAddress] = useState("")
  const [projectBillingType, setProjectBillingType] = useState<"Standard Charge" | "Contract" | "Cost Plus" | "Maintenance">("Standard Charge")
  const [projectContractAmount, setProjectContractAmount] = useState(0)
  const [projectInitialVariation, setProjectInitialVariation] = useState(0)
  const [materialDate, setMaterialDate] = useState("")
  const [materialGstTotal, setMaterialGstTotal] = useState(0)
  const [materialInvoice, setMaterialInvoice] = useState("")
  const [materialItems, setMaterialItems] = useState<materialListType[]>([])
  const [materialSubtotal, setMaterialSubtotal] = useState(0)
  const [materialSupplier, setMaterialSupplier] = useState("")
  const [materialTotal, setMaterialTotal] = useState(0)
  const [materialEntryProductCode, setMaterialEntryProductCode] = useState("")
  const [materialEntryQty, setMaterialEntryQty] = useState(0)
  const [materialEntryDescription, setMaterialEntryDescription] = useState("")
  const [materialEntryExGST, setMaterialEntryExGST] = useState(0.0)
  const [materialEntryGST, setMaterialEntryGST] = useState(0.0)
  const [materialEntryExGSTTotal, setMaterialEntryExGSTTotal] = useState(0.0)
  const [materialEntryTotal, setMaterialEntryTotal] = useState(0.0)
  const [labourDate, setLabourDate] = useState(new Date().toLocaleDateString('sv-SE'))
  const [labourEmployee, setLabourEmployee] = useState<employeeEntryType | undefined>(undefined)
  const [labourType, setLabourType] = useState<"Normal" | "Overtime" | string>("Normal")
  const [labourFrom, setLabourFrom] = useState("09:00")
  const [labourTo, setLabourTo] = useState("17:00")
  const [labourHours, setLabourHours] = useState(0)
  const [labourNotes, setLabourNotes] = useState("")
  const [labourItems, setLabourItems] = useState<labourListType[]>([])
  const [employeeEntries, setEmployeeEntries] = useState<employeeEntryType[]>([])
  const [tempMaterialTotal, setTempMaterialTotal] = useState(0.0)
  const [materialMarkup, setMaterialMarkup] = useState(0)
  const [labourMarkup, setLabourMarkup] = useState(0)
  const tempLabourTotal = labourItems.reduce((accumulator, i) => accumulator + Number(i.total), 0)
  const [labourTotal, setLabourTotal] = useState(0)
  useEffect(() => {
    return () => {
      if (previewUrl) URL.revokeObjectURL(previewUrl)
    }
  }, [previewUrl])

  useEffect(() => {
    const fetchEmployeesData = async () => {
      const result = await axios.get("http://localhost:8080/get/employees")
      setEmployeeEntries(result.data)
    }
    fetchEmployeesData()
  }, [])


  return (
    <div className="relative w-screen min-h-screen">
      <div className="absolute inset-0 -z-50">
        <DotGrid
          baseColor="#1b3038"
          activeColor="#00f0ff"
          dotSize={5}
          gap={15}
          resistance={2000}
          returnDuration={1}
          shockStrength={1}
          proximity={50}
        />
      </div>
      {isProcessingInvoice && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/50 backdrop-blur-md">
          <div className="flex flex-col items-center gap-4 rounded-2xl border border-sidebar-border bg-sidebar-accent/90 px-12 py-10 text-center shadow-2xl">
            <Loader2 className="size-10 animate-spin text-cyan-400" />
            <div>
              <p className="text-lg font-semibold text-neutral-100">Processing your invoice...</p>
              <p className="mt-1 text-sm text-neutral-400">This might take a while.</p>
            </div>
          </div>
        </div>
      )}
      <SidebarProvider>
        <AppSidebar></AppSidebar>
        <SidebarTrigger></SidebarTrigger>
        <SidebarInset className="bg-transparent">
          <div className="w-full h-full py-6 pr-6">
            <BentoGrid className="mx-0 max-w-none md:auto-rows-min">
              <BentoGridItem colSpan={3} className="justify-start space-y-4 p-6">
                <div className="flex items-center gap-2">
                  <div className="flex size-8 items-center justify-center rounded-full bg-sky-500/15">
                    <ClipboardList className="size-4 text-sky-400" />
                  </div>
                  <div>
                    <p className="text-xs font-medium tracking-widest text-neutral-400 uppercase">
                      Top
                    </p>
                    <h2 className="text-2xl font-semibold text-neutral-100">
                      Quick Manual Entry
                    </h2>
                  </div>
                </div>
                <div className="h-px w-full bg-sidebar-border" />

                <div className="grid grid-cols-1 gap-6 lg:grid-cols-3">
                  <div className="space-y-4 lg:col-span-2">
                    <div className="flex flex-col gap-1.5">
                      <label className="text-sm text-neutral-300">Project Name</label>
                      <Input
                        placeholder="Project Name"
                        value={projectName}
                        onChange={(e) => setProjectName(e.target.value)}
                      />
                    </div>

                    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                      <div className="flex flex-col gap-1.5">
                        <label className="text-sm text-neutral-300">Client</label>
                        <Input
                          placeholder="Client"
                          value={projectClient}
                          onChange={(e) => setProjectClient(e.target.value)}
                        />
                      </div>
                      <div className="flex flex-col gap-1.5">
                        <label className="text-sm text-neutral-300">Address</label>
                        <Input
                          placeholder="Address"
                          value={projectAddress}
                          onChange={(e) => setProjectAddress(e.target.value)}
                        />
                      </div>
                    </div>

                    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                      <div className="flex flex-col gap-1.5">
                        <label className="text-sm text-neutral-300">Billing Type</label>
                        <Select
                          placeholder="Standard charge"
                          value={projectBillingType}
                          onChange={(value) => setProjectBillingType(value!.toString() as typeof projectBillingType)}
                        >
                          <SelectTrigger className="w-full">
                            <SelectValue />
                          </SelectTrigger>
                          <SelectContent>
                            <SelectGroup>
                              <SelectItem id="Standard Charge">Standard charge</SelectItem>
                              <SelectItem id="Contract">Contract</SelectItem>
                              <SelectItem id="Cost Plus">Cost Plus</SelectItem>
                              <SelectItem id="Maintenance">Contract</SelectItem>
                            </SelectGroup>
                          </SelectContent>
                        </Select>
                      </div>
                      <div className="flex flex-col gap-1.5">
                        <label className="text-sm text-neutral-300">Contract Amount ex GST</label>
                        <Input value={projectContractAmount} onChange={(e) => setProjectContractAmount(Number(e.target.value))} type="number" placeholder="0" />
                      </div>
                    </div>

                    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                      <div className="flex flex-col gap-1.5">
                        <label className="text-sm text-neutral-300">Initial Variation ex GST</label>
                        <Input
                          type="number"
                          placeholder="0"
                          value={projectInitialVariation}
                          onChange={(e) => setProjectInitialVariation(Number(e.target.value))}
                        />
                      </div>
                    </div>
                  </div>

                  <div className="grid grid-cols-2 gap-4">
                    <div className="rounded-lg border border-sidebar-border px-4 py-3">
                      <p className="text-xs font-medium tracking-widest text-neutral-400 uppercase">
                        Total Contract Price + Variation
                      </p>
                      <p className="mt-1 text-xl font-semibold text-neutral-100">$0.00</p>
                    </div>
                    <div className="rounded-lg border border-sidebar-border px-4 py-3">
                      <p className="text-xs font-medium tracking-widest text-neutral-400 uppercase">
                        Total Cost Incurred
                      </p>
                      <p className="mt-1 text-xl font-semibold text-neutral-100">$0.00</p>
                    </div>
                    <div className="rounded-lg border border-sidebar-border px-4 py-3">
                      <p className="text-xs font-medium tracking-widest text-neutral-400 uppercase">
                        Profit
                      </p>
                      <p className="mt-1 text-xl font-semibold text-emerald-400">$0.00</p>
                    </div>
                    <div className="rounded-lg border border-sidebar-border px-4 py-3">
                      <p className="text-xs font-medium tracking-widest text-neutral-400 uppercase">
                        Margin
                      </p>
                      <p className="mt-1 text-xl font-semibold text-neutral-100">0.0%</p>
                    </div>
                  </div>
                </div>
              </BentoGridItem>

              <BentoGridItem colSpan={3} className="justify-start space-y-4 p-6">
                <div className="flex items-center gap-2">
                  <div className="flex size-8 items-center justify-center rounded-full bg-amber-500/15">
                    <Boxes className="size-4 text-amber-400" />
                  </div>
                  <div>
                    <p className="text-xs font-medium tracking-widest text-neutral-400 uppercase">
                      Body
                    </p>
                    <h2 className="text-2xl font-semibold text-neutral-100">
                      Materials Entry
                    </h2>
                  </div>
                </div>
                <div className="h-px w-full bg-sidebar-border" />

                <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
                  <div className="flex flex-col gap-1.5">
                    <label className="text-sm text-neutral-300">Date</label>
                    <Input type="date" defaultValue="2026-09-20" />
                  </div>
                  {!materialSupplier && <div className="flex flex-col gap-1.5">
                    <label className="text-sm text-neutral-300">Supplier</label>
                    <Select
                      placeholder="Suppliers..."
                      value={materialSupplier}
                      onChange={(value) => setMaterialSupplier(value?.toString() ?? "")}
                    >
                      <SelectTrigger className="w-full">
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectGroup>
                          <SelectItem id="Ferguson">Ferguson</SelectItem>
                        </SelectGroup>
                      </SelectContent>
                    </Select>
                  </div>}
                  {!materialInvoice && <div className="flex flex-col gap-1.5">
                    <label className="text-sm text-neutral-300">Invoice No.</label>
                    <Input onChange={(e) => setMaterialInvoice(e.target.value)} placeholder="Invoice No." />
                  </div>}

                  <div className="flex flex-col gap-1.5">
                    <label className="text-sm text-neutral-300">Product Code</label>
                    <Input onChange={(e) => setMaterialEntryProductCode(e.target.value)} placeholder="Product Code" />
                  </div>
                  <div className="flex flex-col gap-1.5">
                    <label className="text-sm text-neutral-300">Qty</label>
                    <Input onChange={(e) => setMaterialEntryQty(Number(e.target.value))} type="number" placeholder="0" />
                  </div>
                  <div className="flex flex-col gap-1.5">
                    <label className="text-sm text-neutral-300">Description/notes</label>
                    <Input onChange={(e) => setMaterialEntryDescription(e.target.value)} placeholder="Description/notes" />
                  </div>

                  <div className="flex flex-col gap-1.5">
                    <label className="text-sm text-neutral-300">Unit Price ex GST</label>
                    <Input onChange={(e) => { const unitPrice = Number(e.target.value); setMaterialEntryExGST(unitPrice); setMaterialEntryGST((unitPrice * Number(materialEntryQty)) * 0.10); setMaterialEntryExGSTTotal(unitPrice * materialEntryQty); setMaterialEntryTotal((unitPrice * materialEntryQty) + ((unitPrice * Number(materialEntryQty)) * 0.10))}} type="number" placeholder="0.00"/>
                  </div>
                  <div className="flex flex-col gap-1.5">
                    <label className="text-sm text-neutral-300">Net Price ex GST</label>
                    <Input value={materialEntryExGSTTotal.toFixed(2)} type="number" placeholder="0.00" disabled/>
                  </div>
                  <div className="flex flex-col gap-1.5">
                    <label className="text-sm text-neutral-300">
                      GST Amount <span className="text-neutral-500">(10% of net)</span>
                    </label>
                    <Input value = {materialEntryGST.toFixed(2)} type="number" placeholder="0.00" disabled />
                  </div>
                </div>

                <div className="flex flex-col gap-1.5 sm:w-64">
                  <label className="text-sm text-neutral-300">Total Inc GST</label>
                  <Input value={materialEntryTotal} type="number" placeholder="0" disabled />
                </div>

                <Button onClick={() => {
                  setMaterialItems(materialItems => [...materialItems, {product_code: materialEntryProductCode, description: materialEntryDescription, quantity: materialEntryQty, ex_gst: materialEntryExGST, gst: materialEntryGST, total: materialEntryTotal}])
                }} className="w-fit rounded-full bg-emerald-600 text-white hover:bg-emerald-500">
                  Add Material
                </Button>
              </BentoGridItem>

              <BentoGridItem colSpan={3} className="justify-start space-y-4 p-6">
                <div className="flex items-center gap-2">
                  <div className="flex size-8 items-center justify-center rounded-full bg-violet-500/15">
                    <HardHat className="size-4 text-violet-400" />
                  </div>
                  <div>
                    <p className="text-xs font-medium tracking-widest text-neutral-400 uppercase">
                      Body
                    </p>
                    <h2 className="text-2xl font-semibold text-neutral-100">
                      Labour/Subcon Entry
                    </h2>
                    <p className="text-sm italic text-neutral-400">
                      Employees are added in Payroll Section
                    </p>
                  </div>
                </div>
                <div className="h-px w-full bg-sidebar-border" />

                <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
                  <div className="flex flex-col gap-1.5">
                    <label className="text-sm text-neutral-300">Date</label>
                    <Input
                    defaultValue={labourDate}
                    onChange={(e) => setLabourDate(e.target.value)} type="date"/>
                  </div>
                  <div className="flex flex-col gap-1.5">
                    <label className="text-sm text-neutral-300">Employee</label>
                    <Select 
                      placeholder="Employees..."
                      value={labourEmployee?.id ?? ""}
                      onChange={(value) =>
                        {
                          setLabourEmployee(employeeEntries.find((e) => e.id === value))
                        }
                      }
                    >
                      <SelectTrigger className="w-full">
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        {employeeEntries.map((e) => (<SelectGroup key={e.id}>
                          <SelectItem id={e.id} key={e.id}>{e.employee}</SelectItem>
                        </SelectGroup>))}
                      </SelectContent>
                    </Select>
                  </div>
                  <div className="flex flex-col gap-1.5">
                    <label className="text-sm text-neutral-300">Type</label>
                    <Select 
                      placeholder="Normal"
                      value={labourType}
                      onChange={(value) => setLabourType(value?.toString() ?? "")}
                    >
                      <SelectTrigger className="w-full">
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectGroup>
                          <SelectItem id="Normal">Normal</SelectItem>
                          <SelectItem id="Overtime">Overtime</SelectItem>
                        </SelectGroup>
                      </SelectContent>
                    </Select>
                  </div>

                  <div className="flex flex-col gap-1.5">
                    <label className="text-sm text-neutral-300">From</label>
                    <Input onChange={(e) => setLabourFrom(e.target.value)} type="time" defaultValue="09:00" />
                  </div>
                  <div className="flex flex-col gap-1.5">
                    <label className="text-sm text-neutral-300">To</label>
                    <Input
                      type="time" defaultValue={"17:00"}
                      onChange={(e) => setLabourTo(e.target.value)}
                    />
                  </div>
                  <div className="flex flex-col gap-1.5">
                    <label className="text-sm text-neutral-300">Hours</label>
                    <Input onChange={(e) => setLabourHours(Number(e.target.value))} type="number" placeholder="Hours" />
                  </div>
                </div>

                <div className="flex flex-col gap-1.5 sm:w-64">
                  <label className="text-sm text-neutral-300">Total</label>
                    <Input
                      value={(labourHours * (labourType === "Normal" ? (labourEmployee?.normal_rate ?? 0) : (labourEmployee?.ot_rate ?? 0))).toFixed(2)}
                      disabled
                      type="number"
                      placeholder="0.00"
                    />
                </div>

                <div className="flex flex-col gap-1.5">
                  <label className="text-sm text-neutral-300">Notes</label>
                  <Input onChange={(e) => setLabourNotes(e.target.value)} placeholder="Notes" />
                </div>

                <Button
                  onClick={() =>
                    {
                      const id = uuidv4()
                      const total = labourHours * (labourType === "Normal" ? (labourEmployee?.normal_rate ?? 0) : (labourEmployee?.ot_rate ?? 0))
                      setLabourItems((items) => [
                        ...items,
                        {
                          id: id,
                          date: labourDate,
                          person: labourEmployee?.employee ?? "",
                          type: labourType,
                          from: labourFrom,
                          to: labourTo,
                          hours: labourHours,
                          total: total,
                          notes: labourNotes,
                        },
                      ])
                    }
                  }
                  className="w-fit rounded-full bg-emerald-600 text-white hover:bg-emerald-500"
                >
                  Add Labour
                </Button>
              </BentoGridItem>

              <BentoGridItem colSpan={3} className="justify-start space-y-4 p-6">
                <div className="flex items-center gap-2">
                  <div className="flex size-8 items-center justify-center rounded-full bg-cyan-500/15">
                    <ScanLine className="size-4 text-cyan-400" />
                  </div>
                  <div>
                    <p className="text-xs font-medium tracking-widest text-neutral-400 uppercase">
                      Separator
                    </p>
                    <h2 className="text-2xl font-semibold text-neutral-100">
                      AI Invoice Scanner
                    </h2>
                  </div>
                </div>
                <div className="h-px w-full bg-sidebar-border" />

                <input
                  ref={fileInputRef}
                  type="file"
                  accept="image/*,application/pdf"
                  className="hidden"
                  onChange={(e) => loadFile(e.target.files?.[0] ?? null)}
                />

                {!file ? (
                  <div
                    onDragOver={(e) => {
                      e.preventDefault()
                      setIsDraggingOver(true)
                    }}
                    onDragLeave={() => setIsDraggingOver(false)}
                    onDrop={(e) => {
                      e.preventDefault()
                      setIsDraggingOver(false)
                      loadFile(e.dataTransfer.files?.[0] ?? null)
                    }}
                    className={`flex flex-col items-center gap-3 rounded-xl border-2 border-dashed px-6 py-12 text-center transition-colors ${
                      isDraggingOver
                        ? "border-cyan-400 bg-cyan-500/10"
                        : "border-sidebar-border bg-sidebar-accent/20"
                    }`}
                  >
                    <div className="flex size-12 items-center justify-center rounded-full bg-cyan-500/15">
                      <UploadCloud className="size-6 text-cyan-400" />
                    </div>
                    <p className="text-sm font-medium text-neutral-200">Drop Invoice Image/PDF here</p>
                    <p className="text-xs text-neutral-500">
                      Upload an invoice image or PDF and let the scanner pull rows into materials.
                    </p>
                    <Button
                      variant="outline"
                      onClick={() => fileInputRef.current?.click()}
                    >
                      <FileUp className="size-4" />
                      Choose PDF
                    </Button>
                  </div>
                ) : (
                  <div className="space-y-3 rounded-xl border border-sidebar-border bg-sidebar-accent/20 p-4">
                    <div className="flex items-center justify-between gap-3">
                      <p className="truncate text-sm font-medium text-neutral-200">{file.name}</p>
                      <Button variant="ghost" size="icon-sm" onClick={() => clearScan(file.name)}>
                        <X className="size-4" />
                      </Button>
                    </div>
                    <div className="overflow-hidden rounded-lg border border-sidebar-border bg-black/30">
                      {file.type.startsWith("image/") ? (
                        <img src={previewUrl ?? undefined} alt={file.name} className="max-h-96 w-full object-contain" />
                      ) : (
                        <iframe title="Invoice preview" src={previewUrl ?? undefined} className="h-96 w-full" />
                      )}
                    </div>
                  </div>
                )}

                <div className="flex flex-wrap gap-2">
                  <Button onClick={() => extractMaterials(file?.name)} className="w-fit rounded-full bg-emerald-600 text-white hover:bg-emerald-500">
                    <Save className="size-4" />
                    Save Scanned rows to materials
                  </Button>
                  <Button variant="outline" onClick={() => clearScan(file?.name)}>
                    Clear Scan
                  </Button>
                </div>
              </BentoGridItem>

              <BentoGridItem colSpan={3} className="justify-start space-y-4 p-6">
                <div className="flex flex-wrap items-center justify-between gap-4">
                  <div className="flex items-center gap-2">
                    <div className="flex size-8 items-center justify-center rounded-full bg-blue-500/15">
                      <ListChecks className="size-4 text-blue-400" />
                    </div>
                    <div>
                      <p className="text-xs font-medium tracking-widest text-neutral-400 uppercase">
                        Register
                      </p>
                      <h2 className="text-2xl font-semibold text-neutral-100">
                        {registerView === "materials" ? "Materials Register" : "Labour Register"}
                      </h2>
                    </div>
                  </div>
                  <div className="flex items-center gap-2">
                    <Button
                      size="sm"
                      className={
                        registerView === "materials"
                          ? "rounded-full bg-sky-500 text-white hover:bg-sky-400"
                          : "rounded-full"
                      }
                      variant={registerView === "materials" ? undefined : "outline"}
                      onClick={() => setRegisterView("materials")}
                    >
                      Materials
                    </Button>
                    <Button
                      size="sm"
                      className={
                        registerView === "labour"
                          ? "rounded-full bg-sky-500 text-white hover:bg-sky-400"
                          : "rounded-full"
                      }
                      variant={registerView === "labour" ? undefined : "outline"}
                      onClick={() => setRegisterView("labour")}
                    >
                      Labour
                    </Button>
                  </div>
                </div>
                <div className="h-px w-full bg-sidebar-border" />

                <div className="grid grid-cols-2 gap-4 sm:grid-cols-5">
                  {registerView === "materials" ? (
                    <>
                      <div className="rounded-lg border border-sidebar-border px-3 py-2">
                        <p className="text-xs font-medium tracking-widest text-neutral-400 uppercase">Supplier</p>
                        <p className="mt-1 text-sm font-semibold text-neutral-100">{materialSupplier}</p>
                      </div>
                      <div className="rounded-lg border border-sidebar-border px-3 py-2">
                        <p className="text-xs font-medium tracking-widest text-neutral-400 uppercase">Total</p>
                        <p className="mt-1 text-sm font-semibold text-neutral-100">{materialTotal?.toFixed(2)}</p>
                      </div>
                      <div className="rounded-lg border border-sidebar-border px-3 py-2">
                        <p className="text-xs font-medium tracking-widest text-neutral-400 uppercase">Invoice</p>
                        <p className="mt-1 text-sm font-semibold text-neutral-500">{materialInvoice}</p>
                      </div>
                      <div className="rounded-lg border border-sidebar-border px-3 py-2">
                        <p className="text-xs font-medium tracking-widest text-neutral-400 uppercase">Date</p>
                        <p className="mt-1 text-sm font-semibold text-neutral-500">{materialDate}</p>
                      </div>
                      <div className="flex flex-col gap-1 rounded-lg border border-sidebar-border px-3 py-2">
                        <p className="text-xs font-medium tracking-widest text-neutral-400 uppercase">Markup</p>
                        <div className="relative">
                          <Input
                           value={materialMarkup}
                           onChange={(e) => {
                            setMaterialMarkup(Number(e.target.value))
                            setMaterialTotal(tempMaterialTotal * (1 + (Number(e.target.value)/100)))
                            }} placeholder="Input Markup here..." className="h-6 border-0 bg-transparent p-2 pr-6 text-sm" />
                          <span className="pointer-events-none absolute inset-y-0 right-2 flex items-center text-sm text-neutral-400">%</span>
                        </div>
                      </div>
                      <div className="rounded-lg border border-sidebar-border px-3 py-2">
                        <p className="text-xs font-medium tracking-widest text-neutral-400 uppercase">Subtotal</p>
                        <p className="mt-1 text-sm font-semibold text-neutral-500">{materialSubtotal}</p>
                      </div>
                      <div className="rounded-lg border border-sidebar-border px-3 py-2">
                        <p className="text-xs font-medium tracking-widest text-neutral-400 uppercase">GST Total</p>
                        <p className="mt-1 text-sm font-semibold text-neutral-500">{materialGstTotal}</p>
                      </div>
                    </>
                  ) : (
                    <>
                      <div className="rounded-lg border border-sidebar-border px-3 py-2">
                        <p className="text-xs font-medium tracking-widest text-neutral-400 uppercase">Total</p>
                        <p className="mt-1 text-sm font-semibold text-neutral-100">
                          {(labourTotal || tempLabourTotal).toFixed(2)}
                        </p>
                      </div>
                      <div className="flex flex-col gap-1 rounded-lg border border-sidebar-border px-3 py-2">
                        <p className="text-xs font-medium tracking-widest text-neutral-400 uppercase">Markup</p>
                        <div className="relative">
                          <Input
                            value={labourMarkup}
                            onChange={(e) => {setLabourMarkup(Number(e.target.value)); setLabourTotal(tempLabourTotal * (1 + (Number(e.target.value)/100)))}}
                            placeholder="Input Markup here..."
                            className="h-6 border-0 bg-transparent p-2 pr-6 text-sm"
                          />
                          <span className="pointer-events-none absolute inset-y-0 right-2 flex items-center text-sm text-neutral-400">%</span>
                        </div>
                      </div>
                    </>
                  )}
                </div>

                <div className="overflow-x-auto rounded-lg border border-sidebar-border">
                  {registerView === "materials" ? (
                    <table className="w-full min-w-max border-collapse text-sm">
                      <thead>
                        <tr className="border-b border-sidebar-border bg-sidebar-accent/40">
                          <th className="px-3 py-2 text-left text-xs font-medium tracking-widest text-neutral-400 uppercase">
                            Product Code
                          </th>
                          <th className="px-3 py-2 text-left text-xs font-medium tracking-widest text-neutral-400 uppercase">
                            Description
                          </th>
                          <th className="px-3 py-2 text-left text-xs font-medium tracking-widest text-neutral-400 uppercase">
                            Quantity
                          </th>
                          <th className="px-3 py-2 text-left text-xs font-medium tracking-widest text-neutral-400 uppercase">
                            Ex GST(Unit Price)
                          </th>
                          <th className="px-3 py-2 text-left text-xs font-medium tracking-widest text-neutral-400 uppercase">
                            Ex GST(Total)
                          </th>
                          <th className="px-3 py-2 text-left text-xs font-medium tracking-widest text-neutral-400 uppercase">
                            GST
                          </th>
                          <th className="px-3 py-2 text-left text-xs font-medium tracking-widest text-neutral-400 uppercase">
                            Total inc GST
                          </th>
                          <th className="px-3 py-2 text-left text-xs font-medium tracking-widest text-neutral-400 uppercase">
                            Action
                          </th>
                        </tr>
                      </thead>
                      <tbody>
                        {materialItems?.length === 0 ? (
                          <tr>
                            <td colSpan={6} className="px-3 py-6 text-center text-sm text-neutral-500">
                              No materials added to this project yet.
                            </td>
                          </tr>
                        ) : (
                          materialItems?.map((material, index) => (
                            <tr key={index} className="border-b border-sidebar-border last:border-0 hover:bg-sidebar-accent/30">
                              <td className="px-3 py-3 font-medium text-neutral-100 whitespace-nowrap">{material.product_code}</td>
                              <td className="px-3 py-3 text-neutral-300 whitespace-nowrap">{material.description}</td>
                              <td className="px-3 py-3 text-neutral-300 whitespace-nowrap">{material.quantity}</td>
                              <td className="px-3 py-3 text-neutral-300 whitespace-nowrap">${material.ex_gst.toFixed(2)}</td>
                              <td className="px-3 py-3 text-neutral-300 whitespace-nowrap">${(material.ex_gst * material.quantity).toFixed(2)}</td>
                              <td className="px-3 py-3 text-neutral-300 whitespace-nowrap">${material.gst.toFixed(2)}</td>
                              <td className="px-3 py-3 text-neutral-300 whitespace-nowrap">${material.total.toFixed(2)}</td>
                              <td className="px-3 py-3">
                                <button
                                  type="button"
                                  className="rounded-md bg-red-600 px-3 py-1.5 text-xs font-semibold text-white shadow-sm transition-colors hover:bg-red-500 focus:outline-none focus:ring-2 focus:ring-red-400 focus:ring-offset-2 focus:ring-offset-sidebar"
                                  onClick={() => {
                                    setMaterialItems(materialItems?.filter((_, i) => i !== index))
                                  }}
                                >
                                  Delete
                                </button>
                              </td>
                            </tr>
                          ))
                        )}
                      </tbody>
                    </table>
                  ) : (
                    <table className="w-full min-w-max border-collapse text-sm">
                      <thead>
                        <tr className="border-b border-sidebar-border bg-sidebar-accent/40">
                          <th className="px-3 py-2 text-left text-xs font-medium tracking-widest text-neutral-400 uppercase">
                            Date
                          </th>
                          <th className="px-3 py-2 text-left text-xs font-medium tracking-widest text-neutral-400 uppercase">
                            Person
                          </th>
                          <th className="px-3 py-2 text-left text-xs font-medium tracking-widest text-neutral-400 uppercase">
                            Type
                          </th>
                          <th className="px-3 py-2 text-left text-xs font-medium tracking-widest text-neutral-400 uppercase">
                            From
                          </th>
                          <th className="px-3 py-2 text-left text-xs font-medium tracking-widest text-neutral-400 uppercase">
                            To
                          </th>
                          <th className="px-3 py-2 text-left text-xs font-medium tracking-widest text-neutral-400 uppercase">
                            Hours
                          </th>
                          <th className="px-3 py-2 text-left text-xs font-medium tracking-widest text-neutral-400 uppercase">
                            Total
                          </th>
                          <th className="px-3 py-2 text-left text-xs font-medium tracking-widest text-neutral-400 uppercase">
                            Notes
                          </th>
                          <th className="px-3 py-2 text-left text-xs font-medium tracking-widest text-neutral-400 uppercase">
                            Action
                          </th>
                        </tr>
                      </thead>
                      <tbody>
                        {labourItems.length === 0 ? (
                          <tr>
                            <td colSpan={9} className="px-3 py-6 text-center text-sm text-neutral-500">
                              No labour added to this project yet.
                            </td>
                          </tr>
                        ) : (
                          labourItems.map((labour) => (
                            <tr key={labour.id} className="border-b border-sidebar-border last:border-0 hover:bg-sidebar-accent/30">
                              <td className="px-3 py-3 font-medium text-neutral-100 whitespace-nowrap">{labour.date}</td>
                              <td className="px-3 py-3 text-neutral-300 whitespace-nowrap">{labour.person}</td>
                              <td className="px-3 py-3 text-neutral-300 whitespace-nowrap">{labour.type}</td>
                              <td className="px-3 py-3 text-neutral-300 whitespace-nowrap"><input type="time" value={labour.from} disabled></input></td>
                              <td className="px-3 py-3 text-neutral-300 whitespace-nowrap"><input type = "time" value={labour.to} disabled></input></td>
                              <td className="px-3 py-3 text-neutral-300 whitespace-nowrap">{labour.hours}</td>
                              <td className="px-3 py-3 text-neutral-300 whitespace-nowrap">${labour.total.toFixed(2)}</td>
                              <td className="px-3 py-3 text-neutral-300 whitespace-nowrap">{labour.notes}</td>
                              <td className="px-3 py-3">
                                <Button onClick={() => {
                                  setLabourItems((items) => items.filter((item) => item.id !== labour.id))
                                }}>
                                  Delete
                                </Button>
                              </td>
                            </tr>
                          ))
                        )}
                      </tbody>
                    </table>
                  )}
                </div>

                <Button onClick={async() => {
                  const projectId = uuidv4()
                  await saveProject(projectId, projectName, projectClient, projectAddress, projectBillingType, projectContractAmount, projectInitialVariation, materialMarkup, labourMarkup)
                  await saveLabour(projectId, labourItems)
                  await saveMaterials(projectId, materialInvoice, materialSupplier, materialItems)
                }} className="w-full rounded-lg bg-sky-500 text-white hover:bg-sky-400">
                  Save materials alongside project details and labour
                </Button>
              </BentoGridItem>
            </BentoGrid>
          </div>
        </SidebarInset>
      </SidebarProvider>
    </div>
  )

  async function uploadFile(file: File, filename: string) {
    const formData = new FormData
    formData.append("file", file, filename)
    try{
      await axios.post("http://localhost:8080/add/invoice", formData)
    } catch(err){
      console.log("Error uploading file: ", err)
    }
  }
  function loadFile(next: File | null) {
    if (previewUrl) URL.revokeObjectURL(previewUrl)
    if (next) uploadFile(next, next.name)
    setFile(next)
    setPreviewUrl(next ? URL.createObjectURL(next) : null)
  }

  async function clearScan(name: string | undefined) {
    loadFile(null)
    await axios.post("http://localhost:8080/clear/file", {name: name})
    if (fileInputRef.current) fileInputRef.current.value = ""
  }

  async function extractMaterials(name: string | undefined){
    try{
      setIsProcessingInvoice(true)
      const result = await axios.post("http://localhost:8080/extract/materials/invoice", {name: name})
      setMaterialDate(result.data.date)
      setMaterialGstTotal(result.data.gst_total)
      setMaterialInvoice(result.data.invoice)
      setMaterialItems(result.data.items)
      setMaterialSubtotal(result.data.subtotal)
      setMaterialSupplier(result.data.supplier)
      setMaterialTotal(result.data.total)
      setTempMaterialTotal(result.data.total)
      setMaterialMarkup(0)
      setIsProcessingInvoice(false)
      clearScan(name)
    } catch(err){
      console.log(err)
      setIsProcessingInvoice(false)
    }
  }

  async function saveProject(id: string, name: string, client: string, address: string, billingType: string, contractAmount: number, intitialVariation: number, materialMarkup: string | number, labourMarkup: string | number){
    await axios.post("http://localhost:8080/add/project", {id: id, name: name, client: client, address: address, billingType: billingType, contractAmount: contractAmount, intitialVariation: intitialVariation, materialMarkup: materialMarkup, labourMarkup: labourMarkup})
  }

  async function saveLabour(projectId: string, items: labourListType[]){
    const promises = items.map((item) => {
      axios.post(`http://localhost:8080/add/labour/${projectId}`, {date: item.date, employee: item.person, type: item.type, from_time: item.from, to_time: item.to, hours: item.hours, total: item.total, notes: item.notes})
    })
    await Promise.all(promises)
  }

  async function saveMaterials(projectId: string, materialInvoice: string, materialSupplier: string, materialItems: materialListType[]){
    const promises = materialItems.map((item) => {
      const net_price = item.ex_gst * item.quantity 
      const date = materialDate.split("/").reverse().join("/")
      axios.post(`http://localhost:8080/add/material/${projectId}`, {invoice: materialInvoice, supplier: materialSupplier, productCode: item.product_code, quantity: item.quantity, description: item.description, unit_price: item.ex_gst, net_price: net_price, gst: item.gst, total: item.total, date: date })
    })
    await Promise.all(promises)
  }
}
