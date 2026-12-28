import { useRef, useState } from "react"
import { FileSpreadsheet, CheckCircle2, Upload, X, Loader2 } from "lucide-react"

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
import {
  Table,
  TableHeader,
  TableHead,
  TableBody,
  TableRow,
  TableCell,
  TableCaption,
} from "@/components/ui/table"
import axios from "axios"
import {v4 as uuidv4} from "uuid"

function FileUploadCard({
  title,
  description,
  file,
  onChange,
  status,
  toggle,
}: {
  title: string
  description: string
  file: File | null
  onChange: (file: File | null) => void
  status?: React.ReactNode
  toggle?: React.ReactNode
}) {
  const inputRef = useRef<HTMLInputElement>(null)

  return (
    <div className="rounded-lg border border-sidebar-border p-4">
      <div className="flex items-center justify-between gap-2">
        <p className="font-semibold text-neutral-100">{title}</p>
        {toggle}
      </div>
      <p className="mt-1 text-sm text-neutral-400">{description}</p>
      <input
        ref={inputRef}
        type="file"
        accept=".xlsx,.xls,.csv"
        className="hidden"
        onChange={(e) => onChange(e.target.files?.[0] ?? null)}
      />
      <div className="mt-4 flex items-center gap-3">
        {status ?? (
          <Button variant="outline" onClick={() => inputRef.current?.click()}>
            <Upload className="size-4" />
            Upload file
          </Button>
        )}
        <span className="truncate text-sm text-neutral-500">
          {file ? file.name : "No file chosen"}
        </span>
        {file && (
          <Button
            variant="ghost"
            size="icon-sm"
            onClick={() => {
              onChange(null)
              if (inputRef.current) inputRef.current.value = ""
            }}
          >
            <X className="size-4" />
          </Button>
        )}
      </div>
    </div>
  )
}


interface projectType{
  address: string
  billing_type: string
  client: string
  contract_amount_ex_gst: number
  gst: number
  initial_variation: number
  net_profit: number
  profit_margin: number
  project_name: string
  start_date: string
  target_completion_date: string
  total_contract_price: number
}
interface materialType {
  id: string;
  user_id: string;
  product_code: string;
  date: string;
  supplier: string;
  invoice: string;
  quantity: number;
  description: string;
  unit_price: number;
  net_price: number;
  is_inc_gst: boolean;
  gst: number;
  total_inc_gst: number;
  markup: number;
  isVariation: boolean;
  temporary: boolean;
  temporary_id: string;
}

interface labourType{
  date: string
  worker: string
  rate: number
  hours: number
  total: number
  type: string
  notes: string
  isVariation: boolean
  from: string
  to: string
}

export function Excel() {
  const [previewTab, setPreviewTab] = useState<"project" | "materials" | "labour" | "variation">("project")
  const [variationTab, setVariationTab] = useState<"summary" | "materials" | "labour">("summary")
  const [projectDetailsFile, setProjectDetailsFile] = useState<File | null>(null)
  const [materialsFile, setMaterialsFile] = useState<File | null>(null)
  const [labourFile, setLabourFile] = useState<File | null>(null)
  const [isVariationMaterial, setIsVariationMaterial] = useState(false)
  const [isVariationLabour, setIsVariationLabour] = useState(false)
  const [project, setProject] = useState<projectType | null>(null)
  const [materials, setMaterials] = useState<materialType[]>([])
  const [countdown, setCountdown] = useState(0)
  const [page, setPage] = useState(1)
  const [search, setSearch] = useState("")
  const filteredMaterials = materials.filter((material) => material.description.toLowerCase().includes(search.toLowerCase()))
  const totalPages = Math.max(1, Math.ceil(filteredMaterials.length / 10))
  const [variationSearch, setVariationSearch] = useState("")
  const [labour, setLabour] = useState<labourType[]>([])
  const [labourPage, setLabourPage] = useState(1)
  const labourTotalPages = Math.max(1, Math.ceil(labour.length / 10))
  const variationMaterials = materials.filter((material) => material.isVariation)
  const variationLabour = labour.filter((entry) => entry.isVariation)
  const filteredVariationMaterials = variationMaterials.filter((material) => material.description.toLowerCase().includes(variationSearch.toLowerCase()))
  const [variationMaterialsPage, setVariationMaterialsPage] = useState(1)
  const variationMaterialsTotalPages = Math.max(1, Math.ceil(filteredVariationMaterials.length / 10))
  const [variationLabourPage, setVariationLabourPage] = useState(1)
  const variationLabourTotalPages = Math.max(1, Math.ceil(variationLabour.length / 10))
  const [materialMarkup, setMaterialMarkup] = useState(0)
  const [labourMarkup, setLabourMarkup] = useState(0)
  const labourMarkup = useState(0)
  const total_ex_gst = materials.reduce((sum, entry) => {
    const ex_gst = entry.is_inc_gst ? (entry.unit_price / 1.10) : entry.unit_price
    const net_ex_gst = ex_gst * entry.quantity
    return sum + net_ex_gst
  }, 0)
  const total_inc_gst = materials.reduce((sum, entry) => {
    const ex_gst = entry.is_inc_gst ? (entry.unit_price / 1.10) : entry.unit_price
    const net_ex_gst = ex_gst * entry.quantity
    const gst = net_ex_gst * 0.10
    return sum + (net_ex_gst + gst)
  }, 0)
  const total_inc_gst_with_markup = materials.reduce((sum, entry) => {
    const ex_gst = entry.is_inc_gst ? (entry.unit_price / 1.10) : entry.unit_price
    const net_ex_gst = ex_gst * entry.quantity
    const gst = net_ex_gst * 0.10
    const inc_gst = net_ex_gst + gst
    return sum + inc_gst * (1 + (entry.markup / 100))
  }, 0)
  const labour_total = labour.reduce((sum, entry) => {
    return sum + entry.total
  }, 0)
  const variation_total_ex_gst = variationMaterials.reduce((sum, entry) => {
    const ex_gst = entry.is_inc_gst ? (entry.unit_price / 1.10) : entry.unit_price
    const net_ex_gst = ex_gst * entry.quantity
    return sum + net_ex_gst
  }, 0)
  const variation_total_inc_gst = variationMaterials.reduce((sum, entry) => {
    const ex_gst = entry.is_inc_gst ? (entry.unit_price / 1.10) : entry.unit_price
    const net_ex_gst = ex_gst * entry.quantity
    const gst = net_ex_gst * 0.10
    return sum + (net_ex_gst + gst)
  }, 0)
  const variation_total_inc_gst_with_markup = variationMaterials.reduce((sum, entry) => {
    const ex_gst = entry.is_inc_gst ? (entry.unit_price / 1.10) : entry.unit_price
    const net_ex_gst = ex_gst * entry.quantity
    const gst = net_ex_gst * 0.10
    const inc_gst = net_ex_gst + gst
    return sum + inc_gst * (1 + (entry.markup / 100))
  }, 0)
  const variation_labour_total = variationLabour.reduce((sum, entry) => {
    return sum + entry.total
  }, 0)
  const cooldown = countdown > 0 ? (
    <div className="flex w-full flex-col gap-1.5">
      <div className="h-2 w-full rounded-full bg-neutral-800">
        <div className="h-2 rounded-full bg-sky-500" style={{ width: `${(countdown / 60) * 100}%` }} />
      </div>
      <span className="text-sm text-neutral-300">All 15 requests have been exhausted. Wait {countdown}s</span>
    </div>
  ) : null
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
      <SidebarProvider>
        <AppSidebar></AppSidebar>
        <SidebarTrigger></SidebarTrigger>
        <SidebarInset className="bg-transparent">
          <div className="w-full h-full py-6 pr-6">
            <BentoGrid className="mx-0 max-w-none md:auto-rows-min">
              <BentoGridItem colSpan={3} className="justify-start space-y-4 p-6">
                <div className="flex flex-wrap items-start justify-between gap-4">
                  <div className="flex items-center gap-2">
                    <div className="flex size-8 items-center justify-center rounded-full bg-emerald-500/15">
                      <FileSpreadsheet className="size-4 text-emerald-400" />
                    </div>
                    <div>
                      <h2 className="text-2xl font-semibold text-neutral-100">
                        Import from Excel
                      </h2>
                      <p className="text-sm text-neutral-400">
                        Load projects &amp; per-project costs from a spreadsheet
                      </p>
                    </div>
                  </div>
                  <div className="flex items-center gap-2">
                    <span className="inline-flex items-center gap-1.5 rounded-full border border-emerald-500/30 bg-emerald-500/10 px-3 py-1.5 text-sm font-medium text-emerald-400">
                      <CheckCircle2 className="size-4" />
                      Sync successful
                    </span>
                    <Select placeholder="All Projects">
                      <SelectTrigger className="w-40">
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectGroup>
                          <SelectItem id="all">All Projects</SelectItem>
                        </SelectGroup>
                      </SelectContent>
                    </Select>
                  </div>
                </div>
              </BentoGridItem>

              <BentoGridItem colSpan={3} className="justify-start space-y-4 p-6">
                <div>
                  <p className="text-xs font-medium tracking-widest text-neutral-400 uppercase">
                    Source
                  </p>
                  <h2 className="text-2xl font-semibold text-neutral-100">
                    Upload source files
                  </h2>
                  <p className="text-sm text-neutral-400">
                    Add the three files that will eventually feed the import flow.
                  </p>
                </div>
                <div className="h-px w-full bg-sidebar-border" />

                <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                  <FileUploadCard
                    title="Project Details"
                    description="Leftmost tables and summary data."
                    file={projectDetailsFile}
                    onChange={(file) => {
                      setProjectDetailsFile(file)
                      if (file) analyzeProjectFile(file)
                    }}
                    status={cooldown}
                  />
                  <FileUploadCard
                    title="Materials"
                    description="Material lists and related cost lines."
                    file={materialsFile}
                    onChange={(file) => {
                      setMaterialsFile(file)
                      if(file) analyzeMaterialsFile(file, isVariationMaterial)
                    }}
                    toggle={
                      <div className="flex gap-1">
                        <Button
                          size="sm"
                          variant={isVariationMaterial ? "outline" : undefined}
                          className={isVariationMaterial ? "rounded-full" : "rounded-full bg-sky-500 text-white hover:bg-sky-400"}
                          onClick={() => setIsVariationMaterial(false)}
                        >
                          Normal
                        </Button>
                        <Button
                          size="sm"
                          variant={isVariationMaterial ? undefined : "outline"}
                          className={isVariationMaterial ? "rounded-full bg-sky-500 text-white hover:bg-sky-400" : "rounded-full"}
                          onClick={() => setIsVariationMaterial(true)}
                        >
                          Variation
                        </Button>
                      </div>
                    }
                    status={
                      materialsFile && materials.length === 0 ? (
                        <div className="flex items-center gap-2 text-sm text-neutral-300">
                          <Loader2 className="size-4 animate-spin text-sky-400" />
                          Loading Materials...
                        </div>
                      ) : cooldown
                    }
                  />
                  <FileUploadCard
                    title="Labour"
                    description="Timesheets, hours, and labour details."
                    file={labourFile}
                    onChange={(file) => {setLabourFile(file)
                        if(file) analyzeLabourFile(file, isVariationLabour)
                      }
                    }
                    toggle={
                      <div className="flex gap-1">
                        <Button
                          size="sm"
                          variant={isVariationLabour ? "outline" : undefined}
                          className={isVariationLabour ? "rounded-full" : "rounded-full bg-sky-500 text-white hover:bg-sky-400"}
                          onClick={() => setIsVariationLabour(false)}
                        >
                          Normal
                        </Button>
                        <Button
                          size="sm"
                          variant={isVariationLabour ? undefined : "outline"}
                          className={isVariationLabour ? "rounded-full bg-sky-500 text-white hover:bg-sky-400" : "rounded-full"}
                          onClick={() => setIsVariationLabour(true)}
                        >
                          Variation
                        </Button>
                      </div>
                    }
                    status={
                      labourFile && labour.length === 0 ? (
                        <div className="flex items-center gap-2 text-sm text-neutral-300">
                          <Loader2 className="size-4 animate-spin text-sky-400" />
                          Loading Labour...
                        </div>
                      ) : cooldown
                    }
                  />
                </div>
              </BentoGridItem>

              <BentoGridItem colSpan={3} className="justify-start space-y-4 p-6">
                <div className="flex flex-wrap items-center justify-between gap-4">
                  <h2 className="text-2xl font-semibold text-neutral-100">
                    Preview
                  </h2>
                  <div className="flex flex-wrap items-center gap-2">
                    <Button
                      size="sm"
                      variant={previewTab === "project" ? undefined : "outline"}
                      className={previewTab === "project" ? "rounded-full bg-sky-500 text-white hover:bg-sky-400" : "rounded-full"}
                      onClick={() => setPreviewTab("project")}
                    >
                      Project
                    </Button>
                    <Button
                      size="sm"
                      variant={previewTab === "materials" ? undefined : "outline"}
                      className={previewTab === "materials" ? "rounded-full bg-sky-500 text-white hover:bg-sky-400" : "rounded-full"}
                      onClick={() => setPreviewTab("materials")}
                    >
                      Materials
                    </Button>
                    <Button
                      size="sm"
                      variant={previewTab === "labour" ? undefined : "outline"}
                      className={previewTab === "labour" ? "rounded-full bg-sky-500 text-white hover:bg-sky-400" : "rounded-full"}
                      onClick={() => setPreviewTab("labour")}
                    >
                      Labour
                    </Button>
                    <Button
                      size="sm"
                      variant={previewTab === "variation" ? undefined : "outline"}
                      className={previewTab === "variation" ? "rounded-full bg-sky-500 text-white hover:bg-sky-400" : "rounded-full"}
                      onClick={() => setPreviewTab("variation")}
                    >
                      Variation
                    </Button>
                    <Button onClick={() => saveAll(project, materials, labour)} className="w-fit rounded-full bg-emerald-600 text-white hover:bg-emerald-500">
                      Save to Project Summary
                    </Button>
                  </div>
                </div>
                <div className="h-px w-full bg-sidebar-border" />

                {previewTab === "project" && (
                  <div className="rounded-lg border border-sidebar-border p-4">
                    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                      <div className="flex flex-col gap-1.5">
                        <label className="text-sm text-neutral-300">Project Name</label>
                        <Input placeholder="Unnamed Project" value={project?.project_name ?? ""} onChange={(e) => setProject({ ...project!, project_name: e.target.value })} />
                      </div>
                      <div className="flex flex-col gap-1.5">
                        <label className="text-sm text-neutral-300">Client</label>
                        <Input placeholder="Unnamed Client" value={project?.client ?? ""} onChange={(e) => setProject({ ...project!, client: e.target.value })} />
                      </div>
                      <div className="flex flex-col gap-1.5 sm:col-span-2">
                        <label className="text-sm text-neutral-300">Address</label>
                        <Input placeholder="No address" value={project?.address ?? ""} onChange={(e) => setProject({ ...project!, address: e.target.value })} />
                      </div>
                      <div className="flex flex-col gap-1.5">
                        <label className="text-sm text-neutral-300">Billing Type</label>
                        <Select placeholder="Select billing type" selectedKey={project?.billing_type ?? null} onSelectionChange={(key) => setProject({ ...project!, billing_type: key as string })}>
                          <SelectTrigger className="w-full">
                            <SelectValue />
                          </SelectTrigger>
                          <SelectContent>
                            <SelectGroup>
                              <SelectItem id="Standard Charge">Standard Charge</SelectItem>
                              <SelectItem id="Contract">Contract</SelectItem>
                              <SelectItem id="Cost Plus">Cost Plus</SelectItem>
                              <SelectItem id="Maintenance">Maintenance</SelectItem>
                            </SelectGroup>
                          </SelectContent>
                        </Select>
                      </div>
                      <div className="flex flex-col gap-1.5">
                        <label className="text-sm text-neutral-300">Contract Amount Ex GST</label>
                        <Input type="number" placeholder="0" value={project?.contract_amount_ex_gst ?? ""} onChange={(e) => setProject({ ...project!, contract_amount_ex_gst: Number(e.target.value) })} />
                      </div>
                      <div className="flex flex-col gap-1.5">
                        <label className="text-sm text-neutral-300">GST</label>
                        <Input type="number" placeholder="0" value={project?.gst ?? ""} onChange={(e) => setProject({ ...project!, gst: Number(e.target.value) })} />
                      </div>
                      <div className="flex flex-col gap-1.5">
                        <label className="text-sm text-neutral-300">Contract Amount Inc GST</label>
                        <Input type="number" placeholder="0" value={project?.total_contract_price ?? ""} onChange={(e) => setProject({ ...project!, total_contract_price: Number(e.target.value) })} />
                      </div>
                      <div className="flex flex-col gap-1.5">
                        <label className="text-sm text-neutral-300">Initial Variation</label>
                        <Input type="number" placeholder="0" value={project?.initial_variation ?? ""} onChange={(e) => setProject({ ...project!, initial_variation: Number(e.target.value) })} />
                      </div>
                      <div className="flex flex-col gap-1.5">
                        <label className="text-sm text-neutral-300">Cost Incurred</label>
                        <Input type="number" placeholder="0" />
                      </div>
                      <div className="flex flex-col gap-1.5">
                        <label className="text-sm text-neutral-300">Profit Margin</label>
                        <Input type="number" placeholder="0" value={project?.profit_margin ?? ""} onChange={(e) => setProject({ ...project!, profit_margin: Number(e.target.value) })} />
                      </div>
                      <div className="flex flex-col gap-1.5">
                        <label className="text-sm text-neutral-300">Profit</label>
                        <Input type="number" placeholder="0" value={project?.net_profit ?? ""} onChange={(e) => setProject({ ...project!, net_profit: Number(e.target.value) })} />
                      </div>
                      <div className="flex flex-col gap-1.5">
                        <label className="text-sm text-neutral-300">Start Date</label>
                        <Input type="date" className="[scheme-dark]" value={project?.start_date ?? ""} onChange={(e) => setProject({ ...project!, start_date: e.target.value })} />
                      </div>
                      <div className="flex flex-col gap-1.5">
                        <label className="text-sm text-neutral-300">Target Completion Date</label>
                        <Input type="date" className="[scheme-dark]" value={project?.target_completion_date ?? ""} onChange={(e) => setProject({ ...project!, target_completion_date: e.target.value })} />
                      </div>
                    </div>
                  </div>
                )}

                {previewTab === "materials" && (
                  <>
                    <div className="grid grid-cols-1 gap-4 sm:grid-cols-3">
                      <div className="rounded-lg border border-sidebar-border px-4 py-3">
                        <p className="text-xs font-medium tracking-widest text-neutral-400 uppercase">Total Ex GST</p>
                        <p className="mt-1 text-xl font-semibold text-neutral-100">${total_ex_gst.toFixed(2)}</p>
                      </div>
                      <div className="rounded-lg border border-sidebar-border px-4 py-3">
                        <p className="text-xs font-medium tracking-widest text-neutral-400 uppercase">Total Inc GST</p>
                        <p className="mt-1 text-xl font-semibold text-neutral-100">${total_inc_gst.toFixed(2)}</p>
                      </div>
                      <div className="rounded-lg border border-sidebar-border px-4 py-3">
                        <p className="text-xs font-medium tracking-widest text-neutral-400 uppercase">Total Inc GST With Markup</p>
                        <p className="mt-1 text-xl font-semibold text-neutral-100">${total_inc_gst_with_markup.toFixed(2)}</p>
                      </div>
                    </div>
                    <Input
                      placeholder="Search by description"
                      value={search}
                      onChange={(e) => {
                        setSearch(e.target.value)
                        setPage(1)
                      }}
                    />
                    <Table>
                      <TableHeader>
                        <TableHead isRowHeader className="w-28">Date</TableHead>
                        <TableHead>Product Code</TableHead>
                        <TableHead>Supplier</TableHead>
                        <TableHead>Invoice</TableHead>
                        <TableHead>Description</TableHead>
                        <TableHead>Quantity</TableHead>
                        <TableHead>Ex GST</TableHead>
                        <TableHead>Net Ex GST</TableHead>
                        <TableHead>GST</TableHead>
                        <TableHead>Total</TableHead>
                        <TableHead>Markup</TableHead>
                        <TableHead>Total With Markup</TableHead>
                      </TableHeader>
                      <TableBody>
                        {filteredMaterials.slice((page - 1) * 10, page * 10).map((material) => {
                          const ex_gst = material.is_inc_gst ? (material.unit_price / 1.10) : material.unit_price //a material with gst is 100% or 1 (base) + 10% or 0.1(gst). Dividing by 1.10 reverts it back to the base value. 1.1/1.1 = 1
                          const net_ex_gst = ex_gst * material.quantity
                          const gst = net_ex_gst * 0.10
                          const total_inc_gst = net_ex_gst + gst
                          return(<TableRow>
                          <TableCell><Input type="date" className="h-auto border-0 bg-transparent p-0 dark:bg-transparent focus-visible:ring-0 scheme-dark" value={material.date} onChange={(e) => setMaterials(materials.map((m) => m === material ? { ...m, date: e.target.value } : m))} /></TableCell>
                          <TableCell><Input className="h-auto border-0 bg-transparent p-0 dark:bg-transparent focus-visible:ring-0" value={material.product_code} onChange={(e) => setMaterials(materials.map((m) => m === material ? { ...m, product_code: e.target.value } : m))} /></TableCell>
                          <TableCell><Input className="h-auto border-0 bg-transparent p-0 dark:bg-transparent focus-visible:ring-0" value={material.supplier} onChange={(e) => setMaterials(materials.map((m) => m === material ? { ...m, supplier: e.target.value } : m))} /></TableCell>
                          <TableCell><Input className="h-auto border-0 bg-transparent p-0 dark:bg-transparent focus-visible:ring-0" value={material.invoice} onChange={(e) => setMaterials(materials.map((m) => m === material ? { ...m, invoice: e.target.value } : m))} /></TableCell>
                          <TableCell><Input className="h-auto border-0 bg-transparent p-0 dark:bg-transparent focus-visible:ring-0" value={material.description} onChange={(e) => setMaterials(materials.map((m) => m === material ? { ...m, description: e.target.value } : m))} /></TableCell>
                          <TableCell><Input type="number" className="h-auto border-0 bg-transparent p-0 dark:bg-transparent focus-visible:ring-0 [appearance:textfield] [&::-webkit-inner-spin-button]:appearance-none" value={material.quantity} onChange={(e) => setMaterials(materials.map((m) => m === material ? { ...m, quantity: Number(e.target.value) } : m))} /></TableCell>
                          <TableCell>${ex_gst.toFixed(2)}</TableCell>
                          <TableCell>${net_ex_gst.toFixed(2)}</TableCell>
                          <TableCell>${(gst).toFixed(2)}</TableCell>
                          <TableCell>${(total_inc_gst).toFixed(2)}</TableCell>
                          <TableCell><div className="flex items-center"><Input type="number" className="h-auto border-0 bg-transparent p-0 dark:bg-transparent focus-visible:ring-0 [appearance:textfield] [&::-webkit-inner-spin-button]:appearance-none" value={material.markup} onChange={(e) => setMaterials(materials.map((m) => m === material ? { ...m, markup: Number(e.target.value) } : m))} />%</div></TableCell>
                          <TableCell>${(total_inc_gst * (1 + (material.markup / 100))).toFixed(2)}</TableCell>
                        </TableRow>)})}
                      </TableBody>
                    </Table>
                    {filteredMaterials.length > 10 && (
                      <div className="flex items-center justify-end gap-2 text-sm text-neutral-300">
                        <Button size="sm" variant="outline" isDisabled={page === 1} onClick={() => setPage(page - 1)}>
                          Prev
                        </Button>
                        <Input
                          type="number"
                          className="w-16 text-center"
                          min={1}
                          max={totalPages}
                          value={page}
                          onChange={(e) => setPage(Math.min(totalPages, Math.max(1, Number(e.target.value))))}
                        />
                        <span>of {totalPages}</span>
                        <Button size="sm" variant="outline" isDisabled={page === totalPages} onClick={() => setPage(page + 1)}>
                          Next
                        </Button>
                      </div>
                    )}
                    {!variationMaterials && (
                      <TableCaption>No materials loaded from a spreadsheet yet.</TableCaption>
                    )}
                  </>
                )}

                {previewTab === "labour" && (
                  <>
                    <div className="grid grid-cols-1 gap-4 sm:grid-cols-3">
                      <div className="rounded-lg border border-sidebar-border px-4 py-3">
                        <p className="text-xs font-medium tracking-widest text-neutral-400 uppercase">Total</p>
                        <p className="mt-1 text-xl font-semibold text-neutral-100">${labour_total.toFixed(2)}</p>
                      </div>
                    </div>
                    <Table>
                      <TableHeader>
                        <TableHead isRowHeader className="w-28">Date</TableHead>
                        <TableHead>Worker</TableHead>
                        <TableHead>Rate</TableHead>
                        <TableHead>Hours</TableHead>
                        <TableHead>Total</TableHead>
                        <TableHead>Type</TableHead>
                        <TableHead>Notes</TableHead>
                      </TableHeader>
                      <TableBody>
                        {labour.slice((labourPage - 1) * 10, labourPage * 10).map((item) => (<TableRow>
                          <TableCell><Input type="date" className="h-auto border-0 bg-transparent p-0 dark:bg-transparent focus-visible:ring-0 scheme-dark" value={item.date} onChange={(e) => setLabour(labour.map((l) => l === item ? { ...l, date: e.target.value } : l))} /></TableCell>
                          <TableCell><Input className="h-auto border-0 bg-transparent p-0 dark:bg-transparent focus-visible:ring-0" value={item.worker} onChange={(e) => setLabour(labour.map((l) => l === item ? { ...l, worker: e.target.value } : l))} /></TableCell>
                          <TableCell><div className="flex items-center">$<Input type="number" className="h-auto border-0 bg-transparent p-0 dark:bg-transparent focus-visible:ring-0 [appearance:textfield] [&::-webkit-inner-spin-button]:appearance-none" value={item.rate} onChange={(e) => setLabour(labour.map((l) => l === item ? { ...l, rate: Number(e.target.value) } : l))} /></div></TableCell>
                          <TableCell><Input type="number" className="h-auto border-0 bg-transparent p-0 dark:bg-transparent focus-visible:ring-0 [appearance:textfield] [&::-webkit-inner-spin-button]:appearance-none" value={item.hours} onChange={(e) => setLabour(labour.map((l) => l === item ? { ...l, hours: Number(e.target.value) } : l))} /></TableCell>
                          <TableCell><div className="flex items-center">$<Input type="number" className="h-auto border-0 bg-transparent p-0 dark:bg-transparent focus-visible:ring-0 [appearance:textfield] [&::-webkit-inner-spin-button]:appearance-none" value={item.total} onChange={(e) => setLabour(labour.map((l) => l === item ? { ...l, total: Number(e.target.value) } : l))} /></div></TableCell>
                          <TableCell>
                            <Select selectedKey={item.type} onSelectionChange={(key) => setLabour(labour.map((l) => l === item ? { ...l, type: key as string } : l))}>
                              <SelectTrigger className="h-auto border-0 bg-transparent p-0 dark:bg-transparent focus-visible:ring-0 gap-1">
                                <SelectValue />
                              </SelectTrigger>
                              <SelectContent>
                                <SelectGroup>
                                  <SelectItem id="Normal">Normal</SelectItem>
                                  <SelectItem id="Overtime">Overtime</SelectItem>
                                </SelectGroup>
                              </SelectContent>
                            </Select>
                          </TableCell>
                          <TableCell><Input className="h-auto border-0 bg-transparent p-0 dark:bg-transparent focus-visible:ring-0" value={item.notes} onChange={(e) => setLabour(labour.map((l) => l === item ? { ...l, notes: e.target.value } : l))} /></TableCell>
                        </TableRow>))}
                      </TableBody>
                    </Table>
                    {labour.length > 10 && (
                      <div className="flex items-center justify-end gap-2 text-sm text-neutral-300">
                        <Button size="sm" variant="outline" isDisabled={labourPage === 1} onClick={() => setLabourPage(labourPage - 1)}>
                          Prev
                        </Button>
                        <Input
                          type="number"
                          className="w-16 text-center"
                          min={1}
                          max={labourTotalPages}
                          value={labourPage}
                          onChange={(e) => setLabourPage(Math.min(labourTotalPages, Math.max(1, Number(e.target.value))))}
                        />
                        <span>of {labourTotalPages}</span>
                        <Button size="sm" variant="outline" isDisabled={labourPage === labourTotalPages} onClick={() => setLabourPage(labourPage + 1)}>
                          Next
                        </Button>
                      </div>
                    )}
                    <TableCaption>No labour loaded from a spreadsheet yet.</TableCaption>
                  </>
                )}

                {previewTab === "variation" && (
                  <>
                    <div className="flex flex-wrap items-center gap-2">
                      <Button
                        size="sm"
                        variant={variationTab === "summary" ? undefined : "outline"}
                        className={variationTab === "summary" ? "rounded-full bg-sky-500 text-white hover:bg-sky-400" : "rounded-full"}
                        onClick={() => setVariationTab("summary")}
                      >
                        Summary
                      </Button>
                      <Button
                        size="sm"
                        variant={variationTab === "materials" ? undefined : "outline"}
                        className={variationTab === "materials" ? "rounded-full bg-sky-500 text-white hover:bg-sky-400" : "rounded-full"}
                        onClick={() => setVariationTab("materials")}
                      >
                        Materials
                      </Button>
                      <Button
                        size="sm"
                        variant={variationTab === "labour" ? undefined : "outline"}
                        className={variationTab === "labour" ? "rounded-full bg-sky-500 text-white hover:bg-sky-400" : "rounded-full"}
                        onClick={() => setVariationTab("labour")}
                      >
                        Labour
                      </Button>
                    </div>

                    {variationTab === "summary" && (
                      <div className="rounded-lg border border-sidebar-border p-4">
                        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                          <div className="flex flex-col gap-1.5">
                            <label className="text-sm text-neutral-300">Name</label>
                            <Input placeholder="Unnamed Variation" />
                          </div>
                          <div className="flex flex-col gap-1.5">
                            <label className="text-sm text-neutral-300">Subtotal</label>
                            <Input type="number" placeholder="0" />
                          </div>
                          <div className="flex flex-col gap-1.5">
                            <label className="text-sm text-neutral-300">Markup</label>
                            <Input type="number" placeholder="0" />
                          </div>
                          <div className="flex flex-col gap-1.5">
                            <label className="text-sm text-neutral-300">Total</label>
                            <Input type="number" placeholder="0" />
                          </div>
                        </div>
                      </div>
                    )}

                    {variationTab === "materials" && (
                      <>
                        <div className="grid grid-cols-1 gap-4 sm:grid-cols-3">
                          <div className="rounded-lg border border-sidebar-border px-4 py-3">
                            <p className="text-xs font-medium tracking-widest text-neutral-400 uppercase">Total Ex GST</p>
                            <p className="mt-1 text-xl font-semibold text-neutral-100">${variation_total_ex_gst.toFixed(2)}</p>
                          </div>
                          <div className="rounded-lg border border-sidebar-border px-4 py-3">
                            <p className="text-xs font-medium tracking-widest text-neutral-400 uppercase">Total Inc GST</p>
                            <p className="mt-1 text-xl font-semibold text-neutral-100">${variation_total_inc_gst.toFixed(2)}</p>
                          </div>
                          <div className="rounded-lg border border-sidebar-border px-4 py-3">
                            <p className="text-xs font-medium tracking-widest text-neutral-400 uppercase">Total Inc GST With Markup</p>
                            <p className="mt-1 text-xl font-semibold text-neutral-100">${variation_total_inc_gst_with_markup.toFixed(2)}</p>
                          </div>
                        </div>
                        <Input
                          placeholder="Search by description"
                          value={variationSearch}
                          onChange={(e) => {
                            setVariationSearch(e.target.value)
                            setVariationMaterialsPage(1)
                          }}
                        />
                        <Table>
                          <TableHeader>
                            <TableHead isRowHeader className="w-28">Date</TableHead>
                            <TableHead>Product Code</TableHead>
                            <TableHead>Supplier</TableHead>
                            <TableHead>Description</TableHead>
                            <TableHead>Quantity</TableHead>
                            <TableHead>Ex GST</TableHead>
                            <TableHead>GST</TableHead>
                            <TableHead>Total</TableHead>
                          </TableHeader>
                          <TableBody>
                            {filteredVariationMaterials.slice((variationMaterialsPage - 1) * 10, variationMaterialsPage * 10).map((material) => {
                              const ex_gst = material.is_inc_gst ? (material.unit_price / 1.10) : material.unit_price
                              const net_ex_gst = ex_gst * material.quantity
                              const gst = net_ex_gst * 0.10
                              const total_inc_gst = net_ex_gst + gst
                              return (<TableRow>
                                <TableCell>{material.date}</TableCell>
                                <TableCell>{material.product_code}</TableCell>
                                <TableCell>{material.supplier}</TableCell>
                                <TableCell>{material.description}</TableCell>
                                <TableCell>{material.quantity}</TableCell>
                                <TableCell>${ex_gst.toFixed(2)}</TableCell>
                                <TableCell>${gst.toFixed(2)}</TableCell>
                                <TableCell>${total_inc_gst.toFixed(2)}</TableCell>
                              </TableRow>)})}
                          </TableBody>
                        </Table>
                        {filteredVariationMaterials.length > 10 && (
                          <div className="flex items-center justify-end gap-2 text-sm text-neutral-300">
                            <Button size="sm" variant="outline" isDisabled={variationMaterialsPage === 1} onClick={() => setVariationMaterialsPage(variationMaterialsPage - 1)}>
                              Prev
                            </Button>
                            <Input
                              type="number"
                              className="w-16 text-center"
                              min={1}
                              max={variationMaterialsTotalPages}
                              value={variationMaterialsPage}
                              onChange={(e) => setVariationMaterialsPage(Math.min(variationMaterialsTotalPages, Math.max(1, Number(e.target.value))))}
                            />
                            <span>of {variationMaterialsTotalPages}</span>
                            <Button size="sm" variant="outline" isDisabled={variationMaterialsPage === variationMaterialsTotalPages} onClick={() => setVariationMaterialsPage(variationMaterialsPage + 1)}>
                              Next
                            </Button>
                          </div>
                        )}
                        <TableCaption>No materials loaded for this variation yet.</TableCaption>
                      </>
                    )}

                    {variationTab === "labour" && (
                      <>
                        <div className="grid grid-cols-1 gap-4 sm:grid-cols-3">
                          <div className="rounded-lg border border-sidebar-border px-4 py-3">
                            <p className="text-xs font-medium tracking-widest text-neutral-400 uppercase">Total</p>
                            <p className="mt-1 text-xl font-semibold text-neutral-100">${variation_labour_total.toFixed(2)}</p>
                          </div>
                        </div>
                        <Table>
                          <TableHeader>
                            <TableHead isRowHeader className="w-28">Date</TableHead>
                            <TableHead>Worker</TableHead>
                            <TableHead>Rate</TableHead>
                            <TableHead>Hours</TableHead>
                            <TableHead>Total</TableHead>
                            <TableHead>Notes</TableHead>
                          </TableHeader>
                          <TableBody>
                            {variationLabour.slice((variationLabourPage - 1) * 10, variationLabourPage * 10).map((item) => (<TableRow>
                              <TableCell>{item.date}</TableCell>
                              <TableCell>{item.worker}</TableCell>
                              <TableCell>${item.rate}</TableCell>
                              <TableCell>{item.hours}</TableCell>
                              <TableCell>${item.total}</TableCell>
                              <TableCell>{item.notes}</TableCell>
                            </TableRow>))}
                          </TableBody>
                        </Table>
                        {variationLabour.length > 10 && (
                          <div className="flex items-center justify-end gap-2 text-sm text-neutral-300">
                            <Button size="sm" variant="outline" isDisabled={variationLabourPage === 1} onClick={() => setVariationLabourPage(variationLabourPage - 1)}>
                              Prev
                            </Button>
                            <Input
                              type="number"
                              className="w-16 text-center"
                              min={1}
                              max={variationLabourTotalPages}
                              value={variationLabourPage}
                              onChange={(e) => setVariationLabourPage(Math.min(variationLabourTotalPages, Math.max(1, Number(e.target.value))))}
                            />
                            <span>of {variationLabourTotalPages}</span>
                            <Button size="sm" variant="outline" isDisabled={variationLabourPage === variationLabourTotalPages} onClick={() => setVariationLabourPage(variationLabourPage + 1)}>
                              Next
                            </Button>
                          </div>
                        )}
                        <TableCaption>No labour loaded for this variation yet.</TableCaption>
                      </>
                    )}
                  </>
                )}
              </BentoGridItem>
            </BentoGrid>
          </div>
        </SidebarInset>
      </SidebarProvider>
    </div>
  )

  async function analyzeProjectFile(project: File) {
    const formData = new FormData
    formData.append("project", project)
    const result = await axios.post("http://localhost:8080/analyze/projects", formData)
    console.log(result.data.project[0])
    const gottenProject = result.data.project[0]
    const convertDate = (date: string) => {
      const [month, day, year] = date.split("/")
      return `${year}-${month}-${day}`
    }
    setProject({
      ...gottenProject,
      start_date: convertDate(gottenProject.start_date),
      target_completion_date: convertDate(gottenProject.target_completion_date),
    })
  }

  async function analyzeMaterialsFile(materials: File, isVariation: boolean){
    const formData = new FormData()
    const tempID = uuidv4()
    formData.append("materials", materials)
    if (isVariation) {
      formData.append("type", "variation")
    } else {
      formData.append("type", "normal")
    }
    setMaterials([])
    setPage(1)
    const result = await axios.post(`http://localhost:8080/analyze/materials/${tempID}`, formData)
    setMaterials(result.data)
    console.log(result.data)
    setMaterialMarkup(result.data[0]?.markup)
    setCountdown(60)
    const timer = setInterval(() => setCountdown((c) => c - 1), 1000)
    setTimeout(() => clearInterval(timer), 60000)
  }

  async function analyzeLabourFile(labour: File, isVariation: boolean){
    const formData = new FormData()
    formData.append("labour", labour)
    if (isVariation){
      formData.append("type", "variation")
    } else{
      formData.append("type", "normal")
    }
    setLabour([])
    setLabourPage(1)
    const result = await axios.post("http://localhost:8080/analyze/labour", formData)
    setLabour(result.data)
    setLabourMarkup(result.data[0]?.markup)
    console.log(result.data)
    setCountdown(60)
    const timer = setInterval(() => setCountdown((c) => c - 1), 1000)
    setTimeout(() => clearInterval(timer), 60000)
  }

  async function sendMaterials(projectId: string, materials: materialType[]){
    materials.map((item) => {
      const date = item.date.split("/").reverse().join("/")
      axios.post(`http://localhost:8080/add/material/${projectId}`, {invoice: item.invoice, supplier: item.supplier, productCode: item.product_code, quantity: item.quantity, description: item.description, unit_price: item.unit_price, net_price: item.net_price, gst: item.gst, total: item.total_inc_gst, date: date, is_variation: item.isVariation})
    })
  }

  function sendProject(projectId: string, project: projectType | null){
    axios.post(`http://localhost:8080/add/project/${projectId}`, {name: project?.project_name, client: project?.client, address: project?.address, billingType: project?.billing_type, contractAmount: project?.total_contract_price, intitialVariation: project?.initial_variation, materialMarkup: materialMarkup, labourMarkup: labourMarkup})
  }

  function sendLabour(projectId: string, labour: labourType[]){
    labour.map((item) => {
      const date = item.date.replace("-", "/")
      axios.post(`http://localhost:8080/add/labour/${projectId}`, {date: date, employee: item.worker, type: item.type, from_time: item.from, to_time: item.to, hours: item.hours, total: item.total, notes: item.notes})
    })
  }

  async function saveAll(project: projectType | null, materials: materialType[], labour: labourType[]){
    const projectId = uuidv4()
    await Promise.all([
      sendProject(projectId, project),
      sendMaterials(projectId, materials),
      sendLabour(projectId, labour),
    ])
  }
}

